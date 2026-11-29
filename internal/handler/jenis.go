package handler

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"
	"petcare/internal/model"
	"petcare/internal/response"
)

type jenisReq struct {
	NamaJenis string `json:"nama_jenis" validate:"required,max=50"`
	Deskripsi string `json:"deskripsi" validate:"max=2000"`
}

const jenisSelect = "jenis_hewan.*, (SELECT COUNT(*) FROM hewan WHERE hewan.id_jenis = jenis_hewan.id) AS jumlah_hewan"

func (h *Handler) namaJenisTerpakai(nama string, exceptID uint) (bool, error) {
	var n int64
	err := h.DB.Model(&model.JenisHewan{}).
		Where("LOWER(nama_jenis) = ? AND id <> ?", strings.ToLower(nama), exceptID).Count(&n).Error
	return n > 0, err
}

func (h *Handler) ListJenis(c fiber.Ctx) error {
	q := h.DB.Model(&model.JenisHewan{})
	if s := strings.TrimSpace(c.Query("q")); s != "" {
		q = q.Where("LOWER(nama_jenis) LIKE ? ESCAPE '\\'", "%"+escapeLike(strings.ToLower(s))+"%")
	}
	var data []model.JenisHewan
	meta, err := paginate(c, q, &data, func(d *gormDB) *gormDB {
		return d.Select(jenisSelect).Order("nama_jenis ASC")
	})
	if err != nil {
		return err
	}
	return response.OKMeta(c, "Daftar jenis hewan.", data, meta)
}

func (h *Handler) DetailJenis(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	var j model.JenisHewan
	if err := h.DB.Select(jenisSelect).First(&j, id).Error; err != nil {
		return notFoundOr(err, "Jenis hewan tidak ditemukan.")
	}
	return response.OK(c, "Detail jenis hewan.", j)
}

func (h *Handler) TambahJenis(c fiber.Ctx) error {
	var req jenisReq
	if err := parse(c, &req); err != nil {
		return err
	}
	req.NamaJenis = strings.TrimSpace(req.NamaJenis)
	if dup, err := h.namaJenisTerpakai(req.NamaJenis, 0); err != nil {
		return err
	} else if dup {
		return response.InvalidField("nama_jenis", "Nama jenis sudah ada.")
	}
	j := model.JenisHewan{NamaJenis: req.NamaJenis, Deskripsi: req.Deskripsi}
	if err := h.DB.Create(&j).Error; err != nil {
		return err
	}
	return response.Created(c, "Jenis hewan berhasil ditambahkan.", j)
}

func (h *Handler) UbahJenis(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	var j model.JenisHewan
	if err := h.DB.First(&j, id).Error; err != nil {
		return notFoundOr(err, "Jenis hewan tidak ditemukan.")
	}
	var req jenisReq
	if err := parse(c, &req); err != nil {
		return err
	}
	req.NamaJenis = strings.TrimSpace(req.NamaJenis)
	if dup, err := h.namaJenisTerpakai(req.NamaJenis, id); err != nil {
		return err
	} else if dup {
		return response.InvalidField("nama_jenis", "Nama jenis sudah ada.")
	}
	j.NamaJenis, j.Deskripsi = req.NamaJenis, req.Deskripsi
	if err := h.DB.Omit("JumlahHewan").Save(&j).Error; err != nil {
		return err
	}
	return response.OK(c, "Jenis hewan berhasil diperbarui.", j)
}

func (h *Handler) HapusJenis(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	var j model.JenisHewan
	if err := h.DB.First(&j, id).Error; err != nil {
		return notFoundOr(err, "Jenis hewan tidak ditemukan.")
	}
	var n int64
	if err := h.DB.Model(&model.Hewan{}).Where("id_jenis = ?", id).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return response.BadRequest(fmt.Sprintf("Jenis ini masih digunakan oleh %d hewan.", n))
	}
	if err := h.DB.Delete(&j).Error; err != nil {
		return err
	}
	return response.OK(c, "Jenis hewan berhasil dihapus.", nil)
}
