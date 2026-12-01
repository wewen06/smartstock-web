package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/csrf"
	"github.com/gofiber/fiber/v3/middleware/session"
)

// SessionKey adalah kunci session tempat username operator disimpan.
const SessionKey = "operator"

// Auth: halaman wajib login. Request API yang belum login mendapat 401 JSON,
// halaman biasa diarahkan ke /login.
func Auth(c fiber.Ctx) error {
	sess := session.FromContext(c)
	user, _ := sess.Get(SessionKey).(string)
	if user == "" {
		if strings.HasPrefix(c.Path(), "/api/") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "belum login"})
		}
		return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
	}
	c.Locals("username", user)
	return c.Next()
}

// Guest: halaman khusus tamu (login). Operator yang sudah login dikembalikan ke dashboard.
func Guest(c fiber.Ctx) error {
	sess := session.FromContext(c)
	if user, _ := sess.Get(SessionKey).(string); user != "" {
		return c.Redirect().Status(fiber.StatusSeeOther).To("/")
	}
	return c.Next()
}

// ShareData menyiapkan data yang dipakai semua view: token CSRF dan flash message.
// Urutan pemasangan: session -> csrf -> ShareData.
func ShareData(c fiber.Ctx) error {
	c.Locals("csrf", csrf.TokenFromContext(c))

	sess := session.FromContext(c)
	if msg, _ := sess.Get("flash").(string); msg != "" {
		c.Locals("flash", msg)
		sess.Set("flash", "")
	}
	return c.Next()
}
