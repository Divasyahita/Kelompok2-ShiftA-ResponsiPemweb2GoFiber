package handler

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"
	"petcare/internal/model"
	"petcare/internal/response"
)

type jadwalReq struct {
	IDHewan        uint   `json:"id_hewan" validate:"required,gt=0"`
	JenisPerawatan string `json:"jenis_perawatan" validate:"required,oneof='Mandi' 'Vaksinasi' 'Pemeriksaan Kesehatan' 'Potong Kuku' 'Lainnya'"`
	Tanggal        string `json:"tanggal" validate:"required,datetime=2006-01-02"`
	Waktu          string `json:"waktu" validate:"required,datetime=15:04"`
	LokasiKlinik   string `json:"lokasi_klinik" validate:"required,max=150"`
	Catatan        string `json:"catatan" validate:"max=2000"`
	// Hanya dipakai saat ubah: menandai jadwal Selesai.
	StatusJadwal string `json:"status_jadwal" validate:"omitempty,oneof='Terjadwal' 'Selesai'"`
}

func (h *Handler) bentrok(idHewan uint, tanggal, waktu string, exceptID uint) (bool, error) {
	t, _ := parseTanggal(tanggal)
	var n int64
	err := h.DB.Model(&model.Jadwal{}).
		Where("id_hewan = ? AND tanggal = ? AND waktu = ? AND status_jadwal <> ? AND id <> ?",
			idHewan, t, waktu, model.StatusDibatalkan, exceptID).Count(&n).Error
	return n > 0, err
}

func (h *Handler) ambilJadwal(c fiber.Ctx, id uint) (*model.Jadwal, error) {
	var j model.Jadwal
	err := h.DB.Preload("Hewan").Where("id_hewan IN (?)", h.hewanMilikku(c)).First(&j, id).Error
	if err != nil {
		return nil, notFoundOr(err, "Jadwal tidak ditemukan.")
	}
	return &j, nil
}

func (h *Handler) ListJadwal(c fiber.Ctx) error {
	q := h.DB.Model(&model.Jadwal{}).Where("id_hewan IN (?)", h.hewanMilikku(c))
	if v := c.Query("id_hewan"); v != "" {
		q = q.Where("id_hewan = ?", v)
	}
	if v := c.Query("jenis_perawatan"); v != "" {
		q = q.Where("jenis_perawatan = ?", v)
	}
	if v := c.Query("status"); v != "" {
		q = q.Where("status_jadwal = ?", v)
	}
	if v := c.Query("dari"); v != "" {
		t, err := parseTanggal(v)
		if err != nil {
			return response.InvalidField("dari", "dari harus berformat TTTT-BB-HH.")
		}
		q = q.Where("tanggal >= ?", t)
	}
	if v := c.Query("sampai"); v != "" {
		t, err := parseTanggal(v)
		if err != nil {
			return response.InvalidField("sampai", "sampai harus berformat TTTT-BB-HH.")
		}
		q = q.Where("tanggal <= ?", t)
	}
	var data []model.Jadwal
	meta, err := paginate(c, q, &data, func(d *gormDB) *gormDB {
		return d.Preload("Hewan").Order("tanggal ASC, waktu ASC, id ASC")
	})
	if err != nil {
		return err
	}
	return response.OKMeta(c, "Daftar jadwal perawatan.", data, meta)
}

func (h *Handler) DetailJadwal(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	j, err := h.ambilJadwal(c, id)
	if err != nil {
		return err
	}
	return response.OK(c, "Detail jadwal.", j)
}

func (h *Handler) TambahJadwal(c fiber.Ctx) error {
	var req jadwalReq
	if err := parse(c, &req); err != nil {
		return err
	}
	if _, err := h.ambilHewan(c, req.IDHewan); err != nil {
		return response.InvalidField("id_hewan", "Hewan tidak ditemukan.")
	}
	t, _ := parseTanggal(req.Tanggal)
	if t.Before(model.Today()) {
		return response.InvalidField("tanggal", "Tanggal jadwal tidak boleh di masa lalu.")
	}
	if dup, err := h.bentrok(req.IDHewan, req.Tanggal, req.Waktu, 0); err != nil {
		return err
	} else if dup {
		return response.InvalidField("waktu", "Hewan ini sudah memiliki jadwal pada tanggal dan jam yang sama.")
	}
	j := model.Jadwal{
		IDHewan: req.IDHewan, JenisPerawatan: req.JenisPerawatan, Tanggal: t, Waktu: req.Waktu,
		LokasiKlinik: strings.TrimSpace(req.LokasiKlinik), Catatan: req.Catatan,
		StatusJadwal: model.StatusTerjadwal,
	}
	if err := h.DB.Omit("Hewan").Create(&j).Error; err != nil {
		return err
	}
	if err := h.DB.Preload("Hewan").First(&j, j.ID).Error; err != nil {
		return err
	}
	return response.Created(c, "Jadwal berhasil dibuat.", j)
}

// UbahJadwal: hanya jadwal berstatus Terjadwal. Bisa juga menandai Selesai.
func (h *Handler) UbahJadwal(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	j, err := h.ambilJadwal(c, id)
	if err != nil {
		return err
	}
	if j.StatusJadwal != model.StatusTerjadwal {
		return response.BadRequest(fmt.Sprintf("Jadwal berstatus %s tidak dapat diubah.", j.StatusJadwal))
	}
	var req jadwalReq
	if err := parse(c, &req); err != nil {
		return err
	}
	if _, err := h.ambilHewan(c, req.IDHewan); err != nil {
		return response.InvalidField("id_hewan", "Hewan tidak ditemukan.")
	}
	t, _ := parseTanggal(req.Tanggal)
	if !t.Equal(j.Tanggal) && t.Before(model.Today()) {
		return response.InvalidField("tanggal", "Tanggal jadwal tidak boleh di masa lalu.")
	}
	if dup, err := h.bentrok(req.IDHewan, req.Tanggal, req.Waktu, id); err != nil {
		return err
	} else if dup {
		return response.InvalidField("waktu", "Hewan ini sudah memiliki jadwal pada tanggal dan jam yang sama.")
	}
	j.IDHewan, j.JenisPerawatan, j.Tanggal, j.Waktu = req.IDHewan, req.JenisPerawatan, t, req.Waktu
	j.LokasiKlinik, j.Catatan = strings.TrimSpace(req.LokasiKlinik), req.Catatan
	selesai := req.StatusJadwal == model.StatusSelesai
	if selesai {
		j.StatusJadwal = model.StatusSelesai
	}
	if err := h.DB.Omit("Hewan").Save(j).Error; err != nil {
		return err
	}
	if err := h.DB.Preload("Hewan").First(j, id).Error; err != nil {
		return err
	}
	if selesai {
		// Klien menawarkan pembuatan riwayat dari jadwal ini.
		return response.OKMeta(c, "Jadwal ditandai selesai.", j, fiber.Map{"tawarkan_riwayat": true})
	}
	return response.OK(c, "Jadwal berhasil diperbarui.", j)
}

// BatalJadwal: PATCH /jadwal/:id/batal -> status Dibatalkan.
func (h *Handler) BatalJadwal(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	j, err := h.ambilJadwal(c, id)
	if err != nil {
		return err
	}
	if j.StatusJadwal != model.StatusTerjadwal {
		return response.BadRequest(fmt.Sprintf("Jadwal berstatus %s tidak dapat dibatalkan.", j.StatusJadwal))
	}
	if err := h.DB.Model(&model.Jadwal{}).Where("id = ?", id).
		Update("status_jadwal", model.StatusDibatalkan).Error; err != nil {
		return err
	}
	j.StatusJadwal, j.Penanda = model.StatusDibatalkan, ""
	return response.OK(c, "Jadwal berhasil dibatalkan.", j)
}

// HapusJadwal: hapus permanen (untuk jadwal salah input). Ditolak jika sudah punya riwayat.
func (h *Handler) HapusJadwal(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	if _, err := h.ambilJadwal(c, id); err != nil {
		return err
	}
	var n int64
	if err := h.DB.Model(&model.Riwayat{}).Where("id_jadwal = ?", id).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return response.BadRequest("Jadwal ini sudah memiliki riwayat perawatan dan tidak dapat dihapus.")
	}
	if err := h.DB.Delete(&model.Jadwal{}, id).Error; err != nil {
		return err
	}
	return response.OK(c, "Jadwal berhasil dihapus permanen.", nil)
}
