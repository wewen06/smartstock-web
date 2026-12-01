package routes

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/extractors"
	"github.com/gofiber/fiber/v3/middleware/csrf"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/gofiber/fiber/v3/middleware/static"

	"smartstock-dashboard/app/controllers"
	"smartstock-dashboard/app/middleware"
	"smartstock-dashboard/app/mqtt"
	"smartstock-dashboard/config"
)

// Register memasang semua middleware dan route (mirip routes/web.php di Laravel).
func Register(app *fiber.App, cfg *config.Config, mqttClient *mqtt.Client) {
	// ---- health check publik (untuk pinger eksternal) ----
	// Dipasang SEBELUM session/csrf/login supaya bisa diakses tanpa login.
	app.Get("/health", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	// ---- middleware global: urutan wajib session -> csrf -> ShareData ----
	app.Use(session.New(session.Config{
		IdleTimeout:    24 * time.Hour, // sama dengan masa cookie lama (86400 detik)
		CookieHTTPOnly: true,
		CookieSecure:   cfg.CookieSecure,
		CookieSameSite: "Lax",
	}))
	app.Use(csrf.New(csrf.Config{
		CookieHTTPOnly: true,
		CookieSecure:   cfg.CookieSecure,
		CookieSameSite: "Lax",
		// dashboard dibuka lama (SSE), jadi token dibuat tahan lama
		IdleTimeout: 24 * time.Hour,
		// token boleh dikirim lewat header (fetch) atau field form _csrf
		Extractor: extractors.Chain(
			extractors.FromHeader("X-Csrf-Token"),
			extractors.FromForm("_csrf"),
		),
	}))
	app.Use(middleware.ShareData)

	// ---- controller ----
	auth := controllers.AuthController{}
	dashboard := controllers.DashboardController{}
	barang := controllers.BarangController{}

	// batasi percobaan login (anti brute force): 10 kali per menit per IP
	loginLimiter := limiter.New(limiter.Config{
		Max:        10,
		Expiration: time.Minute,
	})

	// ---- route web ----
	app.Get("/login", middleware.Guest, auth.LoginPage)
	app.Post("/login", loginLimiter, middleware.Guest, auth.LoginSubmit)
	app.Post("/logout", auth.Logout)

	app.Get("/", middleware.Auth, dashboard.Index)

	// CRUD barang. /barang/create harus sebelum /barang/:tag
	b := app.Group("/barang", middleware.Auth)
	b.Get("/", barang.Index)
	b.Get("/create", barang.Create)
	b.Post("/", barang.Store)
	b.Get("/:tag/edit", barang.Edit)
	b.Post("/:tag/delete", barang.Delete)
	b.Post("/:tag", barang.Update)

	// ---- route API (URL sama seperti sebelumnya) ----
	registerAPI(app, cfg, mqttClient)

	// ---- file statis: ./public (URL /static/app.js, /static/style.css) ----
	// Harus paling akhir supaya tidak menimpa route di atas.
	app.Get("/*", static.New("./public"))
}