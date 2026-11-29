package handler

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"petcare/internal/middleware"
	"petcare/internal/model"
	"petcare/internal/response"
)

func userID(c fiber.Ctx) uint    { return middleware.UserID(c) }
func adminOnly(c fiber.Ctx) bool { return isAdmin(c) }
func ptrUint(v uint) *uint {
	if v == 0 {
		return nil
	}
	return &v
}
func (h *Handler) TambahHewanUntukPelanggan(c fiber.Ctx) error {
	var x struct {
		UserID       uint     `json:"user_id"`
		NamaHewan    string   `json:"nama_hewan"`
		IDJenis      uint     `json:"id_jenis"`
		Ras          string   `json:"ras"`
		JenisKelamin string   `json:"jenis_kelamin"`
		TanggalLahir string   `json:"tanggal_lahir"`
		BeratKg      *float64 `json:"berat_kg"`
		Warna        string   `json:"warna"`
		Catatan      string   `json:"catatan"`
	}
	if e := parse(c, &x); e != nil {
		return e
	}
	var u model.User
	if e := h.DB.Where("id = ? AND role = ?", x.UserID, model.RolePelanggan).First(&u).Error; e != nil {
		return response.InvalidField("user_id", "Pelanggan tidak ditemukan.")
	}
	req := hewanReq{NamaHewan: x.NamaHewan, IDJenis: x.IDJenis, Ras: x.Ras, JenisKelamin: x.JenisKelamin, TanggalLahir: x.TanggalLahir, BeratKg: x.BeratKg, Warna: x.Warna, Catatan: x.Catatan}
	hw := model.Hewan{UserID: u.ID}
	if e := h.terapkanHewan(&req, &hw); e != nil {
		return e
	}
	if e := h.DB.Create(&hw).Error; e != nil {
		return e
	}
	h.DB.Preload("Jenis").First(&hw, hw.ID)
	return response.Created(c, "Data hewan pelanggan berhasil ditambahkan.", hw)
}
func (h *Handler) WalkIn(c fiber.Ctx) error {
	var x struct {
		UserID      uint    `json:"user_id"`
		IDHewan     uint    `json:"id_hewan"`
		IDLayanan   uint    `json:"id_layanan"`
		Tanggal     string  `json:"tanggal_perawatan"`
		Waktu       string  `json:"waktu"`
		NamaPetugas string  `json:"nama_petugas"`
		Hasil       string  `json:"hasil_pemeriksaan"`
		Biaya       float64 `json:"biaya"`
		Catatan     string  `json:"catatan"`
	}
	if e := parse(c, &x); e != nil {
		return e
	}
	var hw model.Hewan
	if e := h.DB.Where("id = ? AND user_id = ?", x.IDHewan, x.UserID).First(&hw).Error; e != nil {
		return response.InvalidField("id_hewan", "Hewan tidak sesuai dengan pelanggan.")
	}
	var svc model.Layanan
	if e := h.DB.Where("aktif = ?", true).First(&svc, x.IDLayanan).Error; e != nil {
		return response.InvalidField("id_layanan", "Layanan tidak ditemukan.")
	}
	t, e := parseTanggal(x.Tanggal)
	if e != nil || t.After(model.Today()) {
		return response.InvalidField("tanggal_perawatan", "Tanggal perawatan tidak valid.")
	}
	if x.NamaPetugas == "" || x.Biaya < 0 {
		return response.InvalidField("nama_petugas", "Nama petugas wajib diisi dan biaya tidak boleh negatif.")
	}
	if _, e := time.Parse("15:04", x.Waktu); e != nil {
		return response.InvalidField("waktu", "Jam harus berformat HH:MM.")
	}
	b := model.Booking{UserID: x.UserID, IDHewan: x.IDHewan, IDLayanan: x.IDLayanan, Tanggal: t, Waktu: x.Waktu, Status: model.StatusSelesai, Sumber: model.SumberBookingWalkin, HargaSaatBooking: svc.Harga, AdminID: ptrUint(userID(c)), Catatan: x.Catatan}
	r := model.Riwayat{IDHewan: x.IDHewan, IDLayanan: &x.IDLayanan, IDAdmin: ptrUint(userID(c)), TanggalPerawatan: t, JenisPerawatan: "Layanan Klinik", NamaPetugas: x.NamaPetugas, HasilPemeriksaan: x.Hasil, Biaya: x.Biaya, HargaLayanan: svc.Harga, Catatan: x.Catatan}
	e = h.DB.Transaction(func(tx *gorm.DB) error {
		if e := tx.Create(&b).Error; e != nil {
			return e
		}
		r.IDBooking = &b.ID
		if e := tx.Create(&r).Error; e != nil {
			return e
		}
		return nil
	})
	if e != nil {
		return e
	}
	return response.Created(c, "Perawatan walk-in berhasil dicatat.", fiber.Map{"booking": b, "riwayat": r})
}
func (h *Handler) UpdateProfil(c fiber.Ctx) error {
	var x struct {
		Nama    string `json:"nama"`
		Telepon string `json:"telepon"`
		Alamat  string `json:"alamat"`
	}
	if e := parse(c, &x); e != nil {
		return e
	}
	var u model.User
	if e := h.DB.First(&u, userID(c)).Error; e != nil {
		return response.Unauthorized("Akun tidak ditemukan.")
	}
	u.Nama = strings.TrimSpace(x.Nama)
	u.Telepon = x.Telepon
	u.Alamat = x.Alamat
	if u.Nama == "" {
		return response.InvalidField("nama", "Nama wajib diisi.")
	}
	if e := h.DB.Save(&u).Error; e != nil {
		return e
	}
	return response.OK(c, "Profil berhasil diperbarui.", u)
}

func (h *Handler) DashboardPetshop(c fiber.Ctx) error {
	var customers, pets, bookings, pending, histories int64
	q := h.DB.Model(&model.Booking{})
	if !adminOnly(c) {
		q = q.Where("user_id = ?", userID(c))
	}
	if adminOnly(c) {
		h.DB.Model(&model.User{}).Where("role = ?", model.RolePelanggan).Count(&customers)
		h.DB.Model(&model.Hewan{}).Count(&pets)
	} else {
		h.DB.Model(&model.Hewan{}).Where("user_id = ?", userID(c)).Count(&pets)
	}
	q.Count(&bookings)
	q.Where("status = ?", model.StatusMenunggu).Count(&pending)
	hq := h.DB.Model(&model.Riwayat{})
	if !adminOnly(c) {
		hq = hq.Where("id_hewan IN (?)", h.hewanMilikku(c))
	}
	hq.Count(&histories)
	var recent []model.Booking
	q2 := h.DB.Model(&model.Booking{})
	if !adminOnly(c) {
		q2 = q2.Where("user_id = ?", userID(c))
	}
	q2.Preload("Pelanggan").Preload("Hewan.Jenis").Preload("Layanan").Order("created_at DESC").Limit(6).Find(&recent)
	var cost float64
	hq.Select("COALESCE(SUM(biaya),0)").Scan(&cost)
	return response.OK(c, "Ringkasan PetCare.", fiber.Map{"jumlah_pelanggan": customers, "jumlah_hewan": pets, "jumlah_booking": bookings, "booking_menunggu": pending, "jumlah_riwayat": histories, "total_pendapatan": cost, "booking_terbaru": recent})
}

// UnggahFotoProfil menyimpan foto profil milik akun yang sedang login.
func (h *Handler) UnggahFotoProfil(c fiber.Ctx) error {
	fh, err := c.FormFile("foto")
	if err != nil {
		return response.InvalidField("foto", "Pilih foto profil terlebih dahulu.")
	}
	if fh.Size > 2<<20 {
		return response.InvalidField("foto", "Ukuran foto maksimal 2 MB.")
	}
	f, err := fh.Open()
	if err != nil {
		return err
	}
	defer f.Close()
	buf := make([]byte, 512)
	n, _ := io.ReadFull(f, buf)
	ext := ""
	switch http.DetectContentType(buf[:n]) {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	default:
		return response.InvalidField("foto", "Foto harus JPG atau PNG.")
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if err = os.MkdirAll(h.Cfg.UploadDir, 0755); err != nil {
		return err
	}
	name := "profile-" + uuid.NewString() + ext
	out, err := os.Create(filepath.Join(h.Cfg.UploadDir, name))
	if err != nil {
		return err
	}
	_, cpErr := io.Copy(out, io.LimitReader(f, (2<<20)+1))
	closeErr := out.Close()
	if cpErr != nil {
		return cpErr
	}
	if closeErr != nil {
		return closeErr
	}
	var u model.User
	if err = h.DB.First(&u, userID(c)).Error; err != nil {
		_ = os.Remove(filepath.Join(h.Cfg.UploadDir, name))
		return response.Unauthorized("Akun tidak ditemukan.")
	}
	old := u.FotoProfil
	u.FotoProfil = name
	if err = h.DB.Save(&u).Error; err != nil {
		_ = os.Remove(filepath.Join(h.Cfg.UploadDir, name))
		return err
	}
	if old != "" {
		_ = os.Remove(filepath.Join(h.Cfg.UploadDir, filepath.Base(old)))
	}
	return response.OK(c, "Foto profil berhasil diperbarui.", u)
}
