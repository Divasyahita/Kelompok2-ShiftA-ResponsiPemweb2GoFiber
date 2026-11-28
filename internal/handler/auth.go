package handler

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"petcare/internal/middleware"
	"petcare/internal/model"
	"petcare/internal/response"
)

// Sengaja tidak ada field role: registrasi publik tidak bisa memilih menjadi admin.
type registerReq struct {
	Nama     string `json:"nama" validate:"required,max=100"`
	Email    string `json:"email" validate:"required,email,max=150"`
	Password string `json:"password" validate:"required,min=8,max=72"`
	Telepon  string `json:"telepon" validate:"omitempty,max=30"`
	Alamat   string `json:"alamat" validate:"omitempty,max=2000"`
}

type loginReq struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func (h *Handler) Register(c fiber.Ctx) error {
	var req registerReq
	if err := parse(c, &req); err != nil {
		return err
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	var n int64
	if err := h.DB.Model(&model.User{}).Where("email = ?", email).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return response.InvalidField("email", "Email sudah terdaftar.")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u := model.User{Nama: strings.TrimSpace(req.Nama), Email: email, Password: string(hash), Role: model.RolePelanggan, Telepon: strings.TrimSpace(req.Telepon), Alamat: strings.TrimSpace(req.Alamat)}
	if err := h.DB.Create(&u).Error; err != nil {
		// Balapan dengan registrasi lain: unique index menolak; laporkan 422, bukan 500.
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return response.InvalidField("email", "Email sudah terdaftar.")
		}
		return err
	}
	return response.Created(c, "Registrasi berhasil. Silakan login.", u)
}

func (h *Handler) Login(c fiber.Ctx) error {
	var req loginReq
	if err := parse(c, &req); err != nil {
		return err
	}
	var u model.User
	err := h.DB.Where("email = ?", strings.ToLower(strings.TrimSpace(req.Email))).First(&u).Error
	// Pesan sama untuk email tidak ada / sandi salah agar akun tidak dapat ditebak.
	salah := response.Unauthorized("Email atau kata sandi salah.")
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return salah
	} else if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)) != nil {
		return salah
	}
	exp := time.Now().Add(time.Duration(h.Cfg.JWTExpireHours) * time.Hour)
	claims := middleware.Claims{
		UserID: u.ID,
		Role:   u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.Email,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(h.Cfg.JWTSecret))
	if err != nil {
		return err
	}
	return response.OK(c, "Login berhasil.", fiber.Map{
		"token":      token,
		"token_type": "Bearer",
		"expires_at": exp,
		"user":       u,
	})
}

func (h *Handler) Profil(c fiber.Ctx) error {
	var u model.User
	if err := h.DB.First(&u, middleware.UserID(c)).Error; err != nil {
		return response.Unauthorized("Akun tidak ditemukan. Silakan login kembali.")
	}
	return response.OK(c, "Profil pengguna.", u)
}

// Logout: token dihapus di frontend (minimal sesuai ketentuan). Endpoint ini memberi respons konsisten.
func (h *Handler) Logout(c fiber.Ctx) error {
	return response.OK(c, "Logout berhasil. Hapus token di sisi klien.", nil)
}
