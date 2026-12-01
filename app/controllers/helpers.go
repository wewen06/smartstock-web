package controllers

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
)

// dbCtx membuat context dengan batas waktu untuk query database.
func dbCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 10*time.Second)
}

// viewData menggabungkan data halaman dengan data bersama (username, CSRF, flash).
func viewData(c fiber.Ctx, data fiber.Map) fiber.Map {
	if data == nil {
		data = fiber.Map{}
	}
	username, _ := c.Locals("username").(string)
	csrfToken, _ := c.Locals("csrf").(string)
	flash, _ := c.Locals("flash").(string)
	data["Username"] = username
	data["Csrf"] = csrfToken
	data["Flash"] = flash
	return data
}

// setFlash menyimpan pesan sekali-tampil untuk request berikutnya.
// msg harus string baru (hasil fmt.Sprintf / literal), bukan nilai langsung dari request.
func setFlash(c fiber.Ctx, msg string) {
	if sess := session.FromContext(c); sess != nil {
		sess.Set("flash", msg)
	}
}

func jsonError(c fiber.Ctx, code int, msg string) error {
	return c.Status(code).JSON(fiber.Map{"error": msg})
}
