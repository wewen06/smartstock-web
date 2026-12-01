package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	MQTTBroker string
	MQTTBase   string
	HTTPPort   string

	// Opsional (baru). Semua punya default yang aman untuk pengembangan lokal.
	AppEnv        string // isi "production" saat deploy
	CookieSecure  bool   // isi COOKIE_SECURE=true bila diakses lewat HTTPS
	AdminUser     string
	AdminPassword string

	// Untuk deploy (hosting MySQL/MariaDB). Semua opsional.
	DatabaseURL        string // bila diisi (DATABASE_URL, mis. mysql://user:pass@host:3306/db), dipakai menggantikan DB_HOST/DB_PORT/dst
	DBSSLMode          string // DB_SSLMODE: disable (default) atau require (aktifkan TLS ke MySQL)
	TelemetriIntervalS int    // TELEMETRI_INTERVAL_DETIK: jeda minimal simpan telemetri ke DB (0 = simpan semua)
}

func Load() *Config {
	return &Config{
		DBHost:     Get("DB_HOST", "localhost"),
		DBPort:     Get("DB_PORT", "3306"),
		DBUser:     Get("DB_USER", "smartstock"),
		DBPassword: Get("DB_PASSWORD", "smartstock123"),
		DBName:     Get("DB_NAME", "smartstock"),
		MQTTBroker: Get("MQTT_BROKER", "tcp://broker.hivemq.com:1883"),
		MQTTBase:   Get("MQTT_BASE", "scm/smartstock/kelompok1"),
		HTTPPort:   Get("HTTP_PORT", Get("PORT", "8080")), // Render memberi port lewat PORT

		AppEnv:        Get("APP_ENV", "development"),
		CookieSecure:  strings.EqualFold(Get("COOKIE_SECURE", "false"), "true"),
		AdminUser:     Get("ADMIN_USER", "admin"),
		AdminPassword: Get("ADMIN_PASSWORD", "admin123"),

		DatabaseURL:        Get("DATABASE_URL", ""),
		DBSSLMode:          Get("DB_SSLMODE", "disable"),
		TelemetriIntervalS: atoi(Get("TELEMETRI_INTERVAL_DETIK", "0")),
	}
}

// Get membaca environment variable, mirip env() di Laravel.
func Get(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

// atoi: ubah string ke int, nilai tidak valid atau negatif dianggap 0.
func atoi(v string) int {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n < 0 {
		return 0
	}
	return n
}