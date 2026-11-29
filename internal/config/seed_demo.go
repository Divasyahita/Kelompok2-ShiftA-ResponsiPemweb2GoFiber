package config

import (
	"log"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"petcare/internal/model"
)

// Migrate membuat/menyesuaikan tabel lalu mengisi data awal (idempoten).
func Migrate(db *gorm.DB, cfg *Config) error {
	if err := db.AutoMigrate(model.All()...); err != nil {
		return err
	}
	// Akun dari versi awal memakai role "user"; samakan ke role pelanggan baru.
	if err := db.Model(&model.User{}).Where("role = ?", "user").Update("role", model.RolePelanggan).Error; err != nil {
		return err
	}
	// Seeder jenis hewan awal.
	awal := []model.JenisHewan{
		{NamaJenis: "Kucing", Deskripsi: "Hewan karnivora kecil; perlu vaksin rutin dan perawatan bulu."},
		{NamaJenis: "Anjing", Deskripsi: "Perlu vaksin rutin, olahraga harian, dan mandi berkala."},
		{NamaJenis: "Kelinci", Deskripsi: "Herbivora; perlu potong kuku berkala dan kandang bersih."},
	}
	for _, j := range awal {
		var n int64
		if err := db.Model(&model.JenisHewan{}).Where("LOWER(nama_jenis) = ?", strings.ToLower(j.NamaJenis)).Count(&n).Error; err != nil {
			return err
		}
		if n == 0 {
			if err := db.Create(&j).Error; err != nil {
				return err
			}
		}
	}
	// Layanan awal agar aplikasi langsung dapat digunakan setelah migrasi.
	layananAwal := []model.Layanan{
		{Nama: "Pemeriksaan Umum", Deskripsi: "Pemeriksaan kondisi kesehatan hewan secara menyeluruh.", Harga: 75000, DurasiMenit: 30, Aktif: true},
		{Nama: "Vaksinasi", Deskripsi: "Layanan vaksinasi sesuai kebutuhan dan usia hewan.", Harga: 150000, DurasiMenit: 30, Aktif: true},
		{Nama: "Grooming", Deskripsi: "Mandi, pengeringan, dan perawatan kebersihan hewan.", Harga: 100000, DurasiMenit: 60, Aktif: true},
		{Nama: "Potong Kuku", Deskripsi: "Perawatan kuku agar tetap bersih dan tidak terlalu panjang.", Harga: 35000, DurasiMenit: 15, Aktif: true},
		{Nama: "Pembersihan Telinga", Deskripsi: "Membersihkan kotoran telinga dengan teknik aman.", Harga: 45000, DurasiMenit: 20, Aktif: true},
		{Nama: "Pembersihan Gigi", Deskripsi: "Perawatan kebersihan gigi dan mulut hewan.", Harga: 85000, DurasiMenit: 30, Aktif: true},
		{Nama: "Obat Cacing", Deskripsi: "Pemberian obat cacing sesuai berat badan dan anjuran dokter.", Harga: 55000, DurasiMenit: 15, Aktif: true},
		{Nama: "Konsultasi Nutrisi", Deskripsi: "Konsultasi kebutuhan pakan dan nutrisi hewan.", Harga: 60000, DurasiMenit: 30, Aktif: true},
		{Nama: "Penitipan Harian", Deskripsi: "Penitipan hewan dengan pemantauan dasar selama satu hari.", Harga: 100000, DurasiMenit: 480, Aktif: true},
		{Nama: "Grooming Premium", Deskripsi: "Paket grooming lengkap dengan perawatan bulu premium.", Harga: 175000, DurasiMenit: 90, Aktif: true},
		{Nama: "Pemeriksaan Kulit", Deskripsi: "Pemeriksaan awal masalah kulit dan kerontokan bulu.", Harga: 90000, DurasiMenit: 35, Aktif: true},
	}
	for _, item := range layananAwal {
		var n int64
		if err := db.Model(&model.Layanan{}).Where("nama = ?", item.Nama).Count(&n).Error; err != nil {
			return err
		}
		if n == 0 {
			if err := db.Create(&item).Error; err != nil {
				return err
			}
		}
	}
	// Admin awal dari environment variable (satu-satunya cara membuat admin).
	if cfg.AdminEmail != "" && cfg.AdminPassword != "" {
		var n int64
		if err := db.Model(&model.User{}).Where("email = ?", cfg.AdminEmail).Count(&n).Error; err != nil {
			return err
		}
		if n == 0 {
			hash, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), bcrypt.DefaultCost)
			if err != nil {
				return err
			}
			if err := db.Create(&model.User{Nama: cfg.AdminNama, Email: cfg.AdminEmail,
				Password: string(hash), Role: model.RoleAdmin}).Error; err != nil {
				return err
			}
			log.Printf("Akun admin awal dibuat: %s", cfg.AdminEmail)
		}
	}
	if cfg.SeedDemo {
		return seedDemo(db)
	}
	return nil
}
