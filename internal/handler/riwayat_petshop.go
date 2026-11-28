package handler

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"petcare/internal/model"
	"petcare/internal/response"
)

func (h *Handler) ListRiwayatPetshop(c fiber.Ctx) error {
	q := h.DB.Model(&model.Riwayat{})
	if !adminOnly(c) {
		q = q.Where("id_hewan IN (?)", h.hewanMilikku(c))
	}
	if s := c.Query("q"); s != "" {
		q = q.Joins("JOIN hewan ON hewan.id = riwayat_perawatan.id_hewan").Where("LOWER(hewan.nama_hewan) LIKE ?", "%"+strings.ToLower(s)+"%")
	}
	var rows []model.Riwayat
	meta, e := paginate(c, q, &rows, func(d *gorm.DB) *gorm.DB {
		return d.Preload("Hewan.Jenis").Preload("Jadwal").Order("tanggal_perawatan DESC,id DESC")
	})
	if e != nil {
		return e
	}
	return response.OKMeta(c, "Riwayat perawatan.", rows, meta)
}
func (h *Handler) SimpanRiwayatPetshop(c fiber.Ctx) error {
	var x struct {
		IDBooking   *uint   `json:"id_booking"`
		IDHewan     uint    `json:"id_hewan"`
		IDLayanan   uint    `json:"id_layanan"`
		Tanggal     string  `json:"tanggal_perawatan"`
		NamaPetugas string  `json:"nama_petugas"`
		Hasil       string  `json:"hasil_pemeriksaan"`
		Biaya       float64 `json:"biaya"`
		Catatan     string  `json:"catatan"`
	}
	if e := parse(c, &x); e != nil {
		return e
	}
	if x.IDHewan == 0 || x.NamaPetugas == "" || x.Biaya < 0 {
		return response.InvalidField("riwayat", "Hewan dan nama petugas wajib diisi, serta biaya tidak boleh negatif.")
	}
	t, e := parseTanggal(x.Tanggal)
	if e != nil || t.After(model.Today()) {
		return response.InvalidField("tanggal_perawatan", "Tanggal perawatan tidak valid.")
	}
	if e = h.DB.First(&model.Hewan{}, x.IDHewan).Error; e != nil {
		return response.InvalidField("id_hewan", "Data hewan tidak ditemukan.")
	}
	r := model.Riwayat{IDHewan: x.IDHewan, IDBooking: x.IDBooking, IDLayanan: ptrUint(x.IDLayanan), IDAdmin: ptrUint(userID(c)), TanggalPerawatan: t, NamaPetugas: x.NamaPetugas, HasilPemeriksaan: x.Hasil, Biaya: x.Biaya, HargaLayanan: x.Biaya, Catatan: x.Catatan, JenisPerawatan: "Layanan Klinik"}
	if x.IDBooking != nil {
		var b model.Booking
		if e = h.DB.First(&b, *x.IDBooking).Error; e != nil {
			return response.InvalidField("id_booking", "Booking tidak ditemukan.")
		}
		if b.Status != model.StatusDikonfirmasi {
			return response.BadRequest("Riwayat hanya dapat dibuat dari booking yang sudah dikonfirmasi.")
		}
		if b.IDHewan != x.IDHewan {
			return response.InvalidField("id_hewan", "Hewan tidak sesuai dengan booking.")
		}
		r.IDLayanan = &b.IDLayanan
		r.HargaLayanan = b.HargaSaatBooking
	}
	e = h.DB.Transaction(func(tx *gorm.DB) error {
		if e := tx.Create(&r).Error; e != nil {
			return e
		}
		if x.IDBooking != nil {
			return tx.Model(&model.Booking{}).Where("id = ?", *x.IDBooking).Update("status", model.StatusSelesai).Error
		}
		return nil
	})
	if e != nil {
		return e
	}
	h.DB.Preload("Hewan.Jenis").First(&r, r.ID)
	return response.Created(c, "Riwayat perawatan berhasil disimpan.", r)
}
func ptrUint(v uint) *uint {
	if v == 0 {
		return nil
	}
	return &v
}
func (h *Handler) HapusRiwayatPetshop(c fiber.Ctx) error {
	id, e := parseID(c)
	if e != nil {
		return e
	}
	if e = h.DB.Delete(&model.Riwayat{}, id).Error; e != nil {
		return e
	}
	return response.OK(c, "Riwayat berhasil dihapus.", nil)
}
