package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"petcare/internal/response"
)

type Claims struct {
	UserID uint   `json:"uid"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

const (
	keyUserID = "user_id"
	keyRole   = "role"
)

// Auth memverifikasi header "Authorization: Bearer <token>".
func Auth(secret string) fiber.Handler {
	return func(c fiber.Ctx) error {
		h := c.Get("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			return response.Unauthorized("Token tidak ditemukan. Silakan login.")
		}
		raw := strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
		claims := &Claims{}
		tok, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
			return []byte(secret), nil
		}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
		if err != nil || !tok.Valid {
			return response.Unauthorized("Token tidak valid atau sudah kedaluwarsa. Silakan login kembali.")
		}
		c.Locals(keyUserID, claims.UserID)
		c.Locals(keyRole, claims.Role)
		return c.Next()
	}
}

// HanyaPeran membatasi akses ke peran tertentu. WAJIB diletakkan SEBELUM handler
// pada definisi route Fiber v3, karena handler dijalankan sesuai urutan penulisan.
func HanyaPeran(peran ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		role := Role(c)
		for _, p := range peran {
			if role == p {
				return c.Next()
			}
		}
		return response.Forbidden("Anda tidak memiliki hak akses untuk tindakan ini.")
	}
}

func UserID(c fiber.Ctx) uint {
	id, _ := c.Locals(keyUserID).(uint)
	return id
}

func Role(c fiber.Ctx) string {
	r, _ := c.Locals(keyRole).(string)
	return r
}
