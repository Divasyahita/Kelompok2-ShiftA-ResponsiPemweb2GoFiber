package handler

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"petcare/internal/model"
	"petcare/internal/response"
)

func (h *Handler) ListLayanan(c fiber.Ctx) error {
	q := h.DB.Model(&model.Layanan{})
	if !adminOnly(c) {
		q = q.Where("aktif = ?", true)
	}
	if s := strings.TrimSpace(c.Query("q")); s != "" {
		q = q.Where("LOWER(nama) LIKE ?", "%"+escapeLike(strings.ToLower(s))+"%")
	}
	var rows []model.Layanan
	meta, err := paginate(c, q, &rows, func(d *gorm.DB) *gorm.DB { return d.Order("nama ASC") })
	if err != nil {
		return err
	}
	return response.OKMeta(c, "Daftar layanan.", rows, meta)
}

func (h *Handler) SimpanLayanan(c fiber.Ctx) error {
	var x struct {
		Nama        string  `json:"nama"`
		Deskripsi   string  `json:"deskripsi"`
		Harga       float64 `json:"harga"`
		DurasiMenit int     `json:"durasi_menit"`
		Aktif       *bool   `json:"aktif"`
	}
	if err := parse(c, &x); err != nil {
		return err
	}
	x.Nama = strings.TrimSpace(x.Nama)
	if x.Nama == "" || x.Harga < 0 || x.DurasiMenit < 1 {
		return response.InvalidField("layanan", "Nama, harga nonnegatif, dan durasi minimal 1 menit wajib diisi.")
	}
	aktif := true
	if x.Aktif != nil {
		aktif = *x.Aktif
	}
	row := model.Layanan{Nama: x.Nama, Deskripsi: x.Deskripsi, Harga: x.Harga, DurasiMenit: x.DurasiMenit, Aktif: aktif}
	if id := c.Params("id"); id != "" {
		n, e := strconv.ParseUint(id, 10, 64)
		if e != nil {
			return response.BadRequest("ID layanan tidak valid.")
		}
		var old model.Layanan
		if e = h.DB.First(&old, n).Error; e != nil {
			return notFoundOr(e, "Layanan tidak ditemukan.")
		}
		old.Nama = row.Nama
		old.Deskripsi = row.Deskripsi
		old.Harga = row.Harga
		old.DurasiMenit = row.DurasiMenit
		old.Aktif = row.Aktif
		if e = h.DB.Save(&old).Error; e != nil {
			return e
		}
		return response.OK(c, "Layanan berhasil diperbarui.", old)
	}
	if err := h.DB.Create(&row).Error; err != nil {
		return response.InvalidField("nama", "Nama layanan sudah digunakan.")
	}
	return response.Created(c, "Layanan berhasil ditambahkan.", row)
}

func (h *Handler) HapusLayanan(c fiber.Ctx) error {
	id, e := parseID(c)
	if e != nil {
		return e
	}
	var n int64
	if e = h.DB.Model(&model.Booking{}).Where("id_layanan = ?", id).Count(&n).Error; e != nil {
		return e
	}
	if n > 0 {
		if e = h.DB.Model(&model.Layanan{}).Where("id = ?", id).Update("aktif", false).Error; e != nil {
			return e
		}
		return response.OK(c, "Layanan sudah digunakan, sehingga dinonaktifkan.", nil)
	}
	if e = h.DB.Delete(&model.Layanan{}, id).Error; e != nil {
		return e
	}
	return response.OK(c, "Layanan berhasil dihapus.", nil)
}
