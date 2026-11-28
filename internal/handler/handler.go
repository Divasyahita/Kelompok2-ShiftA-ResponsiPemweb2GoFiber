package handler

import (
	"errors"
	"math"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"petcare/internal/config"
	"petcare/internal/middleware"
	"petcare/internal/model"
	"petcare/internal/response"
	"petcare/internal/validation"
)

type Handler struct {
	DB  *gorm.DB
	Cfg *config.Config
}

func New(db *gorm.DB, cfg *config.Config) *Handler { return &Handler{DB: db, Cfg: cfg} }

const (
	layoutTanggal = "2006-01-02"
	// Nilai enum jenis perawatan dipakai bersama oleh Jadwal dan Riwayat.
	oneofPerawatan = "oneof='Mandi' 'Vaksinasi' 'Pemeriksaan Kesehatan' 'Potong Kuku' 'Lainnya'"
)

func parseID(c fiber.Ctx) (uint, error) {
	n, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || n == 0 {
		return 0, response.BadRequest("ID tidak valid.")
	}
	return uint(n), nil
}

// parse: bind JSON lalu validasi. Mengembalikan 400 (JSON rusak) atau 422 (tidak valid).
func parse(c fiber.Ctx, dto any) error {
	if err := c.Bind().Body(dto); err != nil {
		return response.BadRequest("Format permintaan tidak valid.")
	}
	return validation.Struct(dto)
}

func parseTanggal(s string) (time.Time, error) {
	return time.ParseInLocation(layoutTanggal, s, time.UTC)
}

func parseTanggalPtr(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := parseTanggal(s)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func notFoundOr(err error, pesan string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return response.NotFound(pesan)
	}
	return err
}

func isAdmin(c fiber.Ctx) bool { return middleware.Role(c) == model.RoleAdmin }

// hewanMilikku: subquery id hewan yang boleh diakses pengguna (admin: semua).
func (h *Handler) hewanMilikku(c fiber.Ctx) *gorm.DB {
	q := h.DB.Model(&model.Hewan{}).Select("id")
	if !isAdmin(c) {
		q = q.Where("user_id = ?", middleware.UserID(c))
	}
	return q
}

// ambilHewan memuat hewan dengan pemeriksaan kepemilikan. Hewan milik orang lain => 404.
func (h *Handler) ambilHewan(c fiber.Ctx, id uint) (*model.Hewan, error) {
	var hw model.Hewan
	q := h.DB.Preload("Jenis")
	if !isAdmin(c) {
		q = q.Where("user_id = ?", middleware.UserID(c))
	}
	if err := q.First(&hw, id).Error; err != nil {
		return nil, notFoundOr(err, "Hewan tidak ditemukan.")
	}
	return &hw, nil
}

type Meta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// paginate menghitung total lalu mengambil satu halaman. `apply` menambahkan Preload/Order
// setelah penghitungan agar COUNT tetap sederhana.
func paginate(c fiber.Ctx, q *gorm.DB, dest any, apply func(*gorm.DB) *gorm.DB) (Meta, error) {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return Meta{}, err
	}
	d := q.Session(&gorm.Session{})
	if apply != nil {
		d = apply(d)
	}
	if err := d.Offset((page - 1) * limit).Limit(limit).Find(dest).Error; err != nil {
		return Meta{}, err
	}
	return Meta{Page: page, Limit: limit, Total: total,
		TotalPages: int(math.Ceil(float64(total) / float64(limit)))}, nil
}

// escapeLike mencegah wildcard % dan _ dari input pengguna.
func escapeLike(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r == '%' || r == '_' || r == '\\' {
			out = append(out, '\\')
		}
		out = append(out, r)
	}
	return string(out)
}
