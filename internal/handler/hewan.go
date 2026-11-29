package handler

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"petcare/internal/middleware"
	"petcare/internal/model"
	"petcare/internal/response"
)

type gormDB = gorm.DB

type hewanReq struct {
	NamaHewan    string   `json:"nama_hewan" validate:"required,max=100"`
	IDJenis      uint     `json:"id_jenis" validate:"required,gt=0"`
	Ras          string   `json:"ras" validate:"max=100"`
	JenisKelamin string   `json:"jenis_kelamin" validate:"required,oneof=Jantan Betina"`
	TanggalLahir string   `json:"tanggal_lahir" validate:"omitempty,datetime=2006-01-02"`
	BeratKg      *float64 `json:"berat_kg" validate:"omitempty,gt=0,lt=10000"`
	Warna        string   `json:"warna" validate:"max=50"`
	Catatan      string   `json:"catatan" validate:"max=2000"`
}

// terapkan memvalidasi aturan bisnis lalu mengisi model.
func (h *Handler) terapkanHewan(req *hewanReq, hw *model.Hewan) error {
	lahir, err := parseTanggalPtr(req.TanggalLahir)
	if err != nil {
		return response.InvalidField("tanggal_lahir", "tanggal lahir harus berformat TTTT-BB-HH.")
	}
	if lahir != nil && lahir.After(model.Today()) {
		return response.InvalidField("tanggal_lahir", "Tanggal lahir tidak boleh di masa depan.")
	}
	var n int64
	if err := h.DB.Model(&model.JenisHewan{}).Where("id = ?", req.IDJenis).Count(&n).Error; err != nil {
		return err
	}
	if n == 0 {
		return response.InvalidField("id_jenis", "Jenis hewan tidak ditemukan.")
	}
	hw.NamaHewan = strings.TrimSpace(req.NamaHewan)
	hw.IDJenis = req.IDJenis
	hw.Ras = strings.TrimSpace(req.Ras)
	hw.JenisKelamin = req.JenisKelamin
	hw.TanggalLahir = lahir
	hw.BeratKg = req.BeratKg
	hw.Warna = strings.TrimSpace(req.Warna)
	hw.Catatan = req.Catatan
	return nil
}

func (h *Handler) ListHewan(c fiber.Ctx) error {
	q := h.DB.Model(&model.Hewan{})
	if !isAdmin(c) {
		q = q.Where("user_id = ?", middleware.UserID(c))
	}
	if s := strings.TrimSpace(c.Query("q")); s != "" {
		q = q.Where("LOWER(nama_hewan) LIKE ? ESCAPE '\\'", "%"+escapeLike(strings.ToLower(s))+"%")
	}
	if j := c.Query("id_jenis"); j != "" {
		q = q.Where("id_jenis = ?", j)
	}
	var data []model.Hewan
	meta, err := paginate(c, q, &data, func(d *gormDB) *gormDB {
		return d.Preload("Jenis").Preload("Pemilik").Order("nama_hewan ASC")
	})
	if err != nil {
		return err
	}
	return response.OKMeta(c, "Daftar hewan.", data, meta)
}

func (h *Handler) DetailHewan(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	hw, err := h.ambilHewan(c, id)
	if err != nil {
		return err
	}
	var jadwal []model.Jadwal
	if err := h.DB.Where("id_hewan = ? AND status_jadwal = ? AND tanggal >= ?", id, model.StatusTerjadwal, model.Today()).
		Order("tanggal ASC, waktu ASC").Limit(5).Find(&jadwal).Error; err != nil {
		return err
	}
	var ringkas struct {
		Jumlah int64   `json:"jumlah"`
		Total  float64 `json:"total_biaya"`
	}
	if err := h.DB.Model(&model.Riwayat{}).Select("COUNT(*) AS jumlah, COALESCE(SUM(biaya),0) AS total").
		Where("id_hewan = ?", id).Scan(&ringkas).Error; err != nil {
		return err
	}
	var terakhir []model.Riwayat
	if err := h.DB.Where("id_hewan = ?", id).Order("tanggal_perawatan DESC, id DESC").Limit(5).Find(&terakhir).Error; err != nil {
		return err
	}
	return response.OK(c, "Detail hewan.", fiber.Map{
		"hewan":            hw,
		"jadwal_mendatang": jadwal,
		"ringkasan_riwayat": fiber.Map{
			"jumlah":      ringkas.Jumlah,
			"total_biaya": ringkas.Total,
			"terakhir":    terakhir,
		},
	})
}

func (h *Handler) TambahHewan(c fiber.Ctx) error {
	var req hewanReq
	if err := parse(c, &req); err != nil {
		return err
	}
	hw := model.Hewan{UserID: middleware.UserID(c)}
	if err := h.terapkanHewan(&req, &hw); err != nil {
		return err
	}
	if err := h.DB.Omit("Jenis").Create(&hw).Error; err != nil {
		return err
	}
	if err := h.DB.Preload("Jenis").First(&hw, hw.ID).Error; err != nil {
		return err
	}
	return response.Created(c, "Hewan berhasil ditambahkan.", hw)
}

func (h *Handler) UbahHewan(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	hw, err := h.ambilHewan(c, id)
	if err != nil {
		return err
	}
	var req hewanReq
	if err := parse(c, &req); err != nil {
		return err
	}
	if err := h.terapkanHewan(&req, hw); err != nil {
		return err
	}
	if err := h.DB.Omit("Jenis").Save(hw).Error; err != nil {
		return err
	}
	if err := h.DB.Preload("Jenis").First(hw, id).Error; err != nil {
		return err
	}
	return response.OK(c, "Hewan berhasil diperbarui.", hw)
}

// HapusHewan menghapus hewan beserta jadwal dan riwayatnya (cascade) dalam satu transaksi.
func (h *Handler) HapusHewan(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	hw, err := h.ambilHewan(c, id)
	if err != nil {
		return err
	}
	var bookings, histories int64
	if err := h.DB.Model(&model.Booking{}).Where("id_hewan = ?", id).Count(&bookings).Error; err != nil {
		return err
	}
	if err := h.DB.Model(&model.Riwayat{}).Where("id_hewan = ?", id).Count(&histories).Error; err != nil {
		return err
	}
	if bookings > 0 || histories > 0 {
		return response.BadRequest("Data hewan memiliki booking atau riwayat perawatan, sehingga tidak dapat dihapus agar rekam perawatan tetap tersimpan.")
	}
	if err := h.DB.Delete(&model.Hewan{}, id).Error; err != nil {
		return err
	}
	h.hapusFile(hw.Foto)
	return response.OK(c, "Data hewan berhasil dihapus.", nil)
}

// ---- Foto (JPG/PNG, maks 2 MB) ----

const maxFoto = 2 << 20

func (h *Handler) hapusFile(nama string) {
	if nama == "" {
		return
	}
	_ = os.Remove(filepath.Join(h.Cfg.UploadDir, filepath.Base(nama)))
}

func (h *Handler) UnggahFoto(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	hw, err := h.ambilHewan(c, id)
	if err != nil {
		return err
	}
	fh, err := c.FormFile("foto")
	if err != nil {
		return response.InvalidField("foto", "File foto wajib dipilih.")
	}
	if fh.Size > maxFoto {
		return response.InvalidField("foto", "Ukuran foto maksimal 2 MB.")
	}
	f, err := fh.Open()
	if err != nil {
		return err
	}
	defer f.Close()
	// Tentukan tipe dari isi file, bukan dari nama/header yang bisa dipalsukan.
	buf := make([]byte, 512)
	nr, _ := io.ReadFull(f, buf)
	var ext string
	switch http.DetectContentType(buf[:nr]) {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	default:
		return response.InvalidField("foto", "Foto harus berformat JPG atau PNG.")
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if err := os.MkdirAll(h.Cfg.UploadDir, 0o755); err != nil {
		return err
	}
	nama := uuid.NewString() + ext
	out, err := os.Create(filepath.Join(h.Cfg.UploadDir, nama))
	if err != nil {
		return err
	}
	_, cerr := io.Copy(out, io.LimitReader(f, maxFoto+1))
	if e := out.Close(); cerr == nil {
		cerr = e
	}
	if cerr != nil {
		return cerr
	}
	lama := hw.Foto
	if err := h.DB.Model(&model.Hewan{}).Where("id = ?", id).
		Updates(map[string]any{"foto": nama, "updated_at": time.Now()}).Error; err != nil {
		h.hapusFile(nama)
		return err
	}
	h.hapusFile(lama)
	hw.Foto = nama
	return response.OK(c, "Foto berhasil diunggah.", hw)
}
