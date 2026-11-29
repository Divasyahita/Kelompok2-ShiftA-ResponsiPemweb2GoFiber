package handler

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"petcare/internal/model"
	"petcare/internal/response"
)

func (h *Handler) ListPelanggan(c fiber.Ctx) error {
	q := h.DB.Model(&model.User{}).Where("role = ?", model.RolePelanggan)
	if s := strings.TrimSpace(c.Query("q")); s != "" {
		like := "%" + escapeLike(strings.ToLower(s)) + "%"
		q = q.Where("LOWER(nama) LIKE ? OR LOWER(email) LIKE ? OR telepon LIKE ?", like, like, like)
	}
	var rows []model.User
	meta, err := paginate(c, q, &rows, func(d *gorm.DB) *gorm.DB { return d.Order("nama ASC") })
	if err != nil {
		return err
	}
	return response.OKMeta(c, "Data pelanggan.", rows, meta)
}

func (h *Handler) TambahPelanggan(c fiber.Ctx) error {
	var x struct {
		Nama     string `json:"nama" validate:"required,max=100"`
		Email    string `json:"email" validate:"required,email,max=150"`
		Password string `json:"password" validate:"required,min=8,max=72"`
		Telepon  string `json:"telepon"`
		Alamat   string `json:"alamat"`
	}
	if err := parse(c, &x); err != nil {
		return err
	}
	x.Nama = strings.TrimSpace(x.Nama)
	x.Email = strings.ToLower(strings.TrimSpace(x.Email))
	if x.Nama == "" || x.Email == "" || len(x.Password) < 8 {
		return response.InvalidField("pelanggan", "Nama, email, dan password minimal 8 karakter wajib diisi.")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(x.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u := model.User{Nama: x.Nama, Email: x.Email, Password: string(hash), Role: model.RolePelanggan, Telepon: x.Telepon, Alamat: x.Alamat}
	if err = h.DB.Create(&u).Error; err != nil {
		return response.InvalidField("email", "Email sudah digunakan atau data tidak valid.")
	}
	return response.Created(c, "Pelanggan berhasil ditambahkan.", u)
}

func (h *Handler) HapusPelanggan(c fiber.Ctx) error {
	id, e := parseID(c)
	if e != nil {
		return e
	}
	var n, historyCount int64
	if e = h.DB.Model(&model.Booking{}).Where("user_id = ?", id).Count(&n).Error; e != nil {
		return e
	}
	if e = h.DB.Model(&model.Riwayat{}).Where("id_hewan IN (?)", h.DB.Model(&model.Hewan{}).Select("id").Where("user_id = ?", id)).Count(&historyCount).Error; e != nil {
		return e
	}
	if n > 0 || historyCount > 0 {
		return response.BadRequest("Pelanggan memiliki transaksi atau riwayat perawatan sehingga tidak dapat dihapus.")
	}
	var foto []string
	if e = h.DB.Model(&model.Hewan{}).Where("user_id = ? AND foto <> ''", id).Pluck("foto", &foto).Error; e != nil {
		return e
	}
	if e = h.DB.Where("user_id = ?", id).Delete(&model.Hewan{}).Error; e != nil {
		return e
	}
	for _, f := range foto {
		h.hapusFile(f)
	}
	if e = h.DB.Where("id = ? AND role = ?", id, model.RolePelanggan).Delete(&model.User{}).Error; e != nil {
		return e
	}
	return response.OK(c, "Pelanggan berhasil dihapus.", nil)
}
