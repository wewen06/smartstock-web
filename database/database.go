package database

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	mysqldrv "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"smartstock-dashboard/config"
)

// DB adalah koneksi GORM yang dipakai seluruh aplikasi (mirip config.DB di materi).
var DB *gorm.DB

// buildDSN menyusun DSN MySQL. Bila DATABASE_URL diisi, itu yang dipakai
// (format "mysql://user:pass@host:3306/db" atau DSN bawaan go-sql-driver);
// bila tidak, dipakai DB_HOST/DB_PORT/DB_USER/DB_PASSWORD/DB_NAME.
func buildDSN(cfg *config.Config) (string, error) {
	var mc *mysqldrv.Config

	if raw := strings.TrimSpace(cfg.DatabaseURL); raw != "" {
		var err error
		if strings.HasPrefix(raw, "mysql://") {
			mc, err = configFromURL(raw)
		} else {
			mc, err = mysqldrv.ParseDSN(raw)
		}
		if err != nil {
			return "", fmt.Errorf("DATABASE_URL tidak valid: %w", err)
		}
	} else {
		mc = mysqldrv.NewConfig()
		mc.User = cfg.DBUser
		mc.Passwd = cfg.DBPassword
		mc.Net = "tcp"
		mc.Addr = net.JoinHostPort(cfg.DBHost, cfg.DBPort)
		mc.DBName = cfg.DBName
		switch strings.ToLower(strings.TrimSpace(cfg.DBSSLMode)) {
		case "", "disable":
			// tanpa TLS (default untuk pengembangan lokal)
		case "skip-verify", "preferred":
			mc.TLSConfig = strings.ToLower(strings.TrimSpace(cfg.DBSSLMode))
		default: // require, true, dst.
			mc.TLSConfig = "true"
		}
	}

	mc.ParseTime = true       // DATETIME dibaca menjadi time.Time
	mc.Loc = time.UTC         // semua waktu disimpan sebagai UTC (tampilan diubah ke WIB di template)
	mc.ClientFoundRows = true // RowsAffected = baris yang cocok, bukan hanya yang berubah
	if mc.Params == nil {
		mc.Params = map[string]string{}
	}
	mc.Params["charset"] = "utf8mb4"
	mc.Params["time_zone"] = "'+00:00'" // CURRENT_TIMESTAMP di server juga UTC

	return mc.FormatDSN(), nil
}

// configFromURL mengubah "mysql://user:pass@host:port/db?tls=true" menjadi Config go-sql-driver.
func configFromURL(raw string) (*mysqldrv.Config, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	mc := mysqldrv.NewConfig()
	mc.Net = "tcp"
	if u.User != nil {
		mc.User = u.User.Username()
		mc.Passwd, _ = u.User.Password()
	}
	port := u.Port()
	if port == "" {
		port = "3306"
	}
	mc.Addr = net.JoinHostPort(u.Hostname(), port)
	mc.DBName = strings.TrimPrefix(u.Path, "/")

	q := u.Query()
	if v := q.Get("tls"); v != "" {
		mc.TLSConfig = v
	} else if v := strings.ToLower(q.Get("ssl-mode") + q.Get("sslmode")); strings.Contains(v, "require") {
		mc.TLSConfig = "true"
	}
	return mc, nil
}

// Connect membuka koneksi ke MySQL / MariaDB.
func Connect(cfg *config.Config) error {
	dsn, err := buildDSN(cfg)
	if err != nil {
		return err
	}

	db, err := gorm.Open(gormmysql.Open(dsn), &gorm.Config{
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
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute) // hindari koneksi basi ("bad connection") dari MySQL

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("gagal ping database: %w", err)
	}

	DB = db
	return nil
}

// Migrate memakai SQL langsung (bukan AutoMigrate), dengan nama tabel, kolom, dan
// tag JSON yang sama seperti versi PostgreSQL. Aman dijalankan berulang kali.
//
// Catatan: tag_id dan username memakai collation utf8mb4_bin agar tetap
// case-sensitive seperti di PostgreSQL (UID "ab" dan "AB" dianggap berbeda).
func Migrate(ctx context.Context) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS telemetri (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			waktu DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			stok_a DOUBLE,
			stok_b DOUBLE,
			fill_a DOUBLE,
			fill_b DOUBLE,
			out_a DOUBLE,
			out_b DOUBLE,
			mode VARCHAR(50),
			konveyor VARCHAR(50),
			pintu VARCHAR(50),
			interlock VARCHAR(50),
			konsisten BOOLEAN,
			INDEX idx_telemetri_waktu (waktu)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS barang (
			tag_id VARCHAR(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin PRIMARY KEY,
			nama VARCHAR(255),
			batch VARCHAR(100),
			lokasi VARCHAR(255),
			status VARCHAR(50),
			update_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS alarm (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			jenis VARCHAR(50),
			ruang VARCHAR(50),
			nilai DOUBLE,
			waktu DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			status VARCHAR(50) DEFAULT 'baru'
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS perintah (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			waktu DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			` + "`operator`" + ` VARCHAR(100),
			topik VARCHAR(255),
			nilai TEXT,
			hasil TEXT
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS ` + "`operator`" + ` (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			username VARCHAR(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL UNIQUE,
			password_hash VARCHAR(255) NOT NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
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
		"INSERT INTO `operator` (username, password_hash) VALUES (?, ?) "+
			"ON DUPLICATE KEY UPDATE username = username", username, string(hash)).Error
}
