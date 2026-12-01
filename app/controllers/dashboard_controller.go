package controllers

import "github.com/gofiber/fiber/v3"

type DashboardController struct{}

// Index menampilkan dashboard utama (data realtime dimuat lewat SSE + /api/*).
func (DashboardController) Index(c fiber.Ctx) error {
	return c.Render("dashboard", viewData(c, nil))
}
