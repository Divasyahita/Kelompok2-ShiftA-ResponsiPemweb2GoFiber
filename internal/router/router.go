package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/logger"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/static"
	"gorm.io/gorm"
	"petcare/internal/config"
	"petcare/internal/handler"
	"petcare/internal/middleware"
	"petcare/internal/model"
	"petcare/internal/response"
	"time"
)

func NewApp(cfg *config.Config, db *gorm.DB, webDir string) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: response.ErrorHandler, BodyLimit: 4 * 1024 * 1024})
	app.Use(recoverer.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{AllowOrigins: cfg.CORSOrigins, AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}, AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"}}))
	h := handler.New(db, cfg)
	auth := middleware.Auth(cfg.JWTSecret)
	admin := middleware.HanyaPeran(model.RoleAdmin)
	api := app.Group("/api")
	api.Get("/health", func(c fiber.Ctx) error { return response.OK(c, "OK", nil) })
	a := api.Group("/auth")
	a.Post("/register", h.Register)
	a.Post("/login", limiter.New(limiter.Config{Max: 10, Expiration: time.Minute}), h.Login)
	a.Get("/profil", auth, h.Profil)
	a.Put("/profil", auth, h.UpdateProfil)
	a.Post("/profil/foto", auth, h.UnggahFotoProfil)
	a.Post("/logout", auth, h.Logout)
	api.Get("/dashboard", auth, h.DashboardPetshop)
	jenis := api.Group("/jenis-hewan", auth)
	jenis.Get("/", h.ListJenis)
	jenis.Get("/:id", h.DetailJenis)
	jenis.Post("/", admin, h.TambahJenis)
	jenis.Put("/:id", admin, h.UbahJenis)
	jenis.Delete("/:id", admin, h.HapusJenis)
	hewan := api.Group("/hewan", auth)
	hewan.Get("/", h.ListHewan)
	hewan.Get("/:id", h.DetailHewan)
	hewan.Post("/", h.TambahHewan)
	hewan.Post("/:id/foto", h.UnggahFoto)
	hewan.Put("/:id", h.UbahHewan)
	hewan.Delete("/:id", h.HapusHewan)
	hewan.Post("/pelanggan", admin, h.TambahHewanUntukPelanggan)
	pelanggan := api.Group("/pelanggan", auth, admin)
	pelanggan.Get("/", h.ListPelanggan)
	pelanggan.Post("/", h.TambahPelanggan)
	pelanggan.Delete("/:id", h.HapusPelanggan)
	layanan := api.Group("/layanan", auth)
	layanan.Get("/", h.ListLayanan)
	layanan.Post("/", admin, h.SimpanLayanan)
	layanan.Put("/:id", admin, h.SimpanLayanan)
	layanan.Delete("/:id", admin, h.HapusLayanan)
	booking := api.Group("/booking", auth)
	booking.Get("/", h.ListBooking)
	booking.Post("/", h.TambahBooking)
	booking.Patch("/:id/status", h.UbahStatusBooking)
	booking.Post("/walk-in", admin, h.WalkIn)
	riwayat := api.Group("/riwayat", auth)
	riwayat.Get("/", h.ListRiwayatPetshop)
	riwayat.Post("/", admin, h.SimpanRiwayatPetshop)
	riwayat.Delete("/:id", admin, h.HapusRiwayatPetshop)
	app.Use("/uploads", static.New(cfg.UploadDir))
	app.Use("/", static.New(webDir))
	return app
}
