package routes

import (
	"github.com/gofiber/fiber/v3"

	"smartstock-dashboard/app/controllers"
	"smartstock-dashboard/app/middleware"
	"smartstock-dashboard/app/mqtt"
	"smartstock-dashboard/config"
)

// registerAPI: endpoint JSON dan SSE yang dipakai dashboard (routes/api.go).
// Semua path identik dengan versi net/http sehingga app.js tidak perlu diubah
// selain mengirim token CSRF pada POST /api/cmd.
func registerAPI(app *fiber.App, cfg *config.Config, mqttClient *mqtt.Client) {
	api := controllers.NewAPIController(cfg, mqttClient)

	g := app.Group("/api", middleware.Auth)
	g.Get("/stok/terkini", api.StokTerkini)
	g.Get("/telemetri", api.TelemetriRange)
	g.Get("/barang", api.BarangList)
	g.Get("/alarm", api.AlarmList)
	g.Post("/cmd", api.KirimPerintah)
	g.Get("/stream", api.Stream)
}
