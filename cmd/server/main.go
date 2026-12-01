package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/template/html/v3"
	"github.com/joho/godotenv"

	"smartstock-dashboard/app/mqtt"
	"smartstock-dashboard/config"
	"smartstock-dashboard/database"
	"smartstock-dashboard/routes"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("[config] .env tidak ditemukan, pakai environment variable")
	}

	cfg := config.Load()
	ctx := context.Background()

	// ---- database (tabel & kolom tidak berubah) ----
	if err := database.Connect(cfg); err != nil {
		log.Fatalf("[db] %v", err)
	}
	if err := database.Migrate(ctx); err != nil {
		log.Fatalf("[db] %v", err)
	}
	log.Println("[db] terhubung dan migrasi selesai")

	// ---- MQTT bridge (topik & format payload tidak berubah) ----
	mqttClient := mqtt.New(cfg)
	if err := mqttClient.Start(ctx); err != nil {
		log.Fatalf("[mqtt] %v", err)
	}
	log.Println("[mqtt] terhubung ke broker")

	if cfg.AdminUser == "admin" && cfg.AdminPassword == "admin123" {
		log.Println("[auth] PERINGATAN: memakai akun default admin/admin123. Set ADMIN_USER dan ADMIN_PASSWORD di .env sebelum deploy.")
	}
	if err := database.SeedOperator(cfg.AdminUser, cfg.AdminPassword); err != nil {
		log.Printf("[auth] seed operator: %v", err)
	}

	// ---- template engine (html/template) ----
	engine := html.New("./views", ".html")
	engine.Reload(cfg.AppEnv != "production") // production: template dibaca sekali
	engine.AddFunc("pathesc", url.PathEscape)
	engine.AddFunc("waktu", func(t time.Time) string {
		wib := time.FixedZone("WIB", 7*60*60)
		return t.In(wib).Format("02 Jan 2006 15:04")
	})

	app := fiber.New(fiber.Config{
		AppName:      "Smart Stock Dashboard",
		Views:        engine,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 0, // wajib 0 agar SSE (/api/stream) tidak terputus
		IdleTimeout:  120 * time.Second,
		ErrorHandler: errorHandler,
	})

	app.Use(recoverer.New())
	app.Use(logger.New())

	routes.Register(app, cfg, mqttClient)

	log.Printf("[http] server berjalan di http://localhost:%s", cfg.HTTPPort)
	if err := app.Listen(":" + cfg.HTTPPort); err != nil {
		log.Fatalf("[http] %v", err)
	}
}

// errorHandler: error 5xx tidak membocorkan detail ke klien (hanya ke log).
func errorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	msg := http.StatusText(code)

	var fe *fiber.Error
	if errors.As(err, &fe) {
		code = fe.Code
		if code < 500 {
			msg = fe.Message
		} else {
			msg = http.StatusText(code)
		}
	}
	if code >= 500 {
		log.Printf("[http] %s %s -> %d: %v", c.Method(), c.Path(), code, err)
	}

	if strings.HasPrefix(c.Path(), "/api/") {
		return c.Status(code).JSON(fiber.Map{"error": msg})
	}
	return c.Status(code).SendString(msg)
}
