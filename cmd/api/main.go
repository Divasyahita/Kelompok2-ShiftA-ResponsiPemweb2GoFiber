package main

import (
	"log"
	"os"

	"petcare/internal/config"
	"petcare/internal/model"
	"petcare/internal/router"
)

func main() {
	cfg := config.Load()
	model.Lokasi = cfg.Lokasi

	db, err := config.OpenDB(cfg)
	if err != nil {
		log.Fatalf("gagal terhubung ke database: %v", err)
	}
	if err := config.Migrate(db, cfg); err != nil {
		log.Fatalf("gagal migrasi/seed: %v", err)
	}
	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		log.Fatalf("gagal membuat folder upload: %v", err)
	}

	webDir := os.Getenv("WEB_DIR")
	if webDir == "" {
		webDir = "./web"
	}
	app := router.NewApp(cfg, db, webDir)
	log.Fatal(app.Listen(":" + cfg.Port))
}
