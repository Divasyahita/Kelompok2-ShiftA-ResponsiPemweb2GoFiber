package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Config struct {
	Port           string
	Lokasi         *time.Location
	CORSOrigins    []string
	UploadDir      string
	DBDriver       string
	DSN            string
	JWTSecret      string
	JWTExpireHours int
	AdminNama      string
	AdminEmail     string
	AdminPassword  string
	SeedDemo       bool
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

// Load membaca konfigurasi dari environment variable (.env dimuat bila ada).
func Load() *Config {
	_ = godotenv.Load()

	tz := env("APP_TZ", "Asia/Jakarta")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	hours, _ := strconv.Atoi(env("JWT_EXPIRE_HOURS", "24"))
	if hours <= 0 {
		hours = 24
	}
	// Banyak platform hosting memakai variabel PORT.
	port := env("APP_PORT", env("PORT", "3000"))

	cfg := &Config{
		Port:           port,
		Lokasi:         loc,
		CORSOrigins:    splitCSV(env("CORS_ORIGINS", "*")),
		UploadDir:      env("UPLOAD_DIR", "./uploads"),
		DBDriver:       strings.ToLower(env("DB_DRIVER", "mysql")),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		JWTExpireHours: hours,
		AdminNama:      env("ADMIN_NAMA", "Administrator"),
		AdminEmail:     strings.ToLower(env("ADMIN_EMAIL", "")),
		AdminPassword:  os.Getenv("ADMIN_PASSWORD"),
		SeedDemo:       strings.ToLower(env("SEED_DEMO", "false")) != "false",
	}
	cfg.DSN = buildDSN(cfg.DBDriver)

	if len(cfg.JWTSecret) < 16 {
		log.Fatal("JWT_SECRET wajib diisi (minimal 16 karakter)")
	}
	return cfg
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func buildDSN(driver string) string {
	if u := os.Getenv("DATABASE_URL"); u != "" {
		return u
	}
	host, port := env("DB_HOST", "127.0.0.1"), env("DB_PORT", "")
	user, pass, name := env("DB_USER", "root"), os.Getenv("DB_PASSWORD"), env("DB_NAME", "petcare")
	switch driver {
	case "postgres":
		if port == "" {
			port = "5432"
		}
		return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
			host, port, user, pass, name, env("DB_SSLMODE", "disable"))
	case "sqlite":
		return env("DB_NAME", "petcare.db")
	default:
		if port == "" {
			port = "3306"
		}
		return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=UTC",
			user, pass, host, port, name)
	}
}

// OpenDB membuka koneksi GORM sesuai DB_DRIVER.
func OpenDB(cfg *Config) (*gorm.DB, error) {
	var dialector gorm.Dialector
	switch cfg.DBDriver {
	case "postgres":
		dialector = postgres.Open(cfg.DSN)
	case "sqlite":
		dialector = sqlite.Open(cfg.DSN)
	case "mysql":
		dialector = mysql.Open(cfg.DSN)
	default:
		return nil, fmt.Errorf("DB_DRIVER tidak dikenal: %s", cfg.DBDriver)
	}
	return gorm.Open(dialector, &gorm.Config{Logger: logger.Default.LogMode(logger.Warn), TranslateError: true})
}
