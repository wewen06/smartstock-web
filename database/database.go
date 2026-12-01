package database

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"smartstock-dashboard/config"
)

// DB adalah koneksi GORM yang dipakai seluruh aplikasi (mirip config.DB di materi).
var DB *gorm.DB

// Connect membuka koneksi ke PostgreSQL. DSN-nya sama seperti sebelumnya
// (sslmode=disable), hanya nilai user/password di-escape dengan benar.
func Connect(cfg *config.Config) error {
	dsn := cfg.DatabaseURL
	if dsn == "" {
		dsn = (&url.URL{
			Scheme:   "postgres",
			User:     url.UserPassword(cfg.DBUser, cfg.DBPassword),
			Host:     net.JoinHostPort(cfg.DBHost, cfg.DBPort),
			Path:     "/" + cfg.DBName,
			RawQuery: "sslmode=" + url.QueryEscape(cfg.DBSSLMode),
		}).String()
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		TranslateError: true, // supaya duplikat key bisa dikenali: gorm.ErrDuplicatedKey
		Logger: gormlogger.New(
			log.New(os.Stdout, "", log.LstdFlags),
			gormlogger.Config{
				SlowThreshold:             500 * time.Millisecond,
				LogLevel:                  gormlogger.Warn,
				IgnoreRecordNotFoundError: true,
			},
		),
	})
	if err != nil {
		return fmt.Errorf("gagal koneksi database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("gagal mengambil koneksi database: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("gagal ping database: %w", err)
	}

	DB = db
	return nil
}

// Migrate memakai SQL yang SAMA PERSIS dengan versi sebelumnya (bukan AutoMigrate).
// Ini disengaja: tabel telemetri/alarm/barang sudah berisi data dari perangkat IoT,
// dan AutoMigrate bisa mengubah tipe kolom yang sudah ada.
func Migrate(ctx context.Context) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS telemetri (
			id BIGSERIAL PRIMARY KEY,
			waktu TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			stok_a DOUBLE PRECISION,
			stok_b DOUBLE PRECISION,
			fill_a DOUBLE PRECISION,
			fill_b DOUBLE PRECISION,
			out_a DOUBLE PRECISION,
			out_b DOUBLE PRECISION,
			mode TEXT,
			konveyor TEXT,
			pintu TEXT,
			interlock TEXT,
			konsisten BOOLEAN
		)`,
		`CREATE INDEX IF NOT EXISTS idx_telemetri_waktu ON telemetri(waktu DESC)`,
		`CREATE TABLE IF NOT EXISTS barang (
			tag_id TEXT PRIMARY KEY,
			nama TEXT,
			batch TEXT,
			lokasi TEXT,
			status TEXT,
			update_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS alarm (
			id BIGSERIAL PRIMARY KEY,
			jenis TEXT,
			ruang TEXT,
			nilai DOUBLE PRECISION,
			waktu TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			status TEXT DEFAULT 'baru'
		)`,
		`CREATE TABLE IF NOT EXISTS perintah (
			id BIGSERIAL PRIMARY KEY,
			waktu TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			operator TEXT,
			topik TEXT,
			nilai TEXT,
			hasil TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS operator (
			id BIGSERIAL PRIMARY KEY,
			username TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL
		)`,
	}
	for _, q := range queries {
		if err := DB.WithContext(ctx).Exec(q).Error; err != nil {
			return fmt.Errorf("migrasi gagal: %w", err)
		}
	}
	return nil
}

// SeedOperator membuat akun operator awal bila belum ada (mirip Seeder di Laravel).
func SeedOperator(username, password string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var n int64
	if err := DB.WithContext(ctx).Table("operator").Where("username = ?", username).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return DB.WithContext(ctx).Exec(
		`INSERT INTO operator (username, password_hash) VALUES (?, ?)
		 ON CONFLICT (username) DO NOTHING`, username, string(hash)).Error
}