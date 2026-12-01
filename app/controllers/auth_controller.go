package controllers

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
	"golang.org/x/crypto/bcrypt"

	"smartstock-dashboard/app/middleware"
	"smartstock-dashboard/app/store"
)

type AuthController struct{}

func (AuthController) LoginPage(c fiber.Ctx) error {
	return c.Render("login", viewData(c, nil))
}

// LoginSubmit: cek username + bcrypt, lalu buat session baru (Regenerate) agar
// session lama tidak bisa dipakai ulang (session fixation).
func (AuthController) LoginSubmit(c fiber.Ctx) error {
	username := strings.TrimSpace(c.FormValue("username"))
	password := c.FormValue("password")

	ctx, cancel := dbCtx()
	defer cancel()

	op, err := store.FindOperator(ctx, username)
	if err != nil {
		return c.Redirect().Status(fiber.StatusSeeOther).To("/login?error=1")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(op.PasswordHash), []byte(password)); err != nil {
		return c.Redirect().Status(fiber.StatusSeeOther).To("/login?error=1")
	}

	sess := session.FromContext(c)
	if err := sess.Regenerate(); err != nil {
		return err
	}
	// op.Username berasal dari database (string baru), aman disimpan di session.
	sess.Set(middleware.SessionKey, op.Username)

	return c.Redirect().Status(fiber.StatusSeeOther).To("/")
}

func (AuthController) Logout(c fiber.Ctx) error {
	sess := session.FromContext(c)
	if err := sess.Reset(); err != nil {
		return err
	}
	return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
}
