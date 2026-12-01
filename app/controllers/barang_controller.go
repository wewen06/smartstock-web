package controllers

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"smartstock-dashboard/app/models"
	"smartstock-dashboard/app/requests"
	"smartstock-dashboard/app/store"
)

// BarangController: CRUD data barang (resource controller ala Laravel).
// Tabel `barang` juga diisi otomatis oleh pembaca RFID, jadi data scan dan data
// manual berada di satu tempat.
type BarangController struct{}

const layoutApp = "layouts/main"

// tagParam mengambil :tag dari URL dan men-decode karakter %XX.
func tagParam(c fiber.Ctx) string {
	raw := c.Params("tag")
	if dec, err := url.PathUnescape(raw); err == nil {
		return strings.Clone(dec)
	}
	return strings.Clone(raw)
}

func formView(c fiber.Ctx, mode string, form requests.BarangRequest, errs map[string]string) fiber.Map {
	title, action := "Tambah Barang", "/barang"
	if mode == "edit" {
		title, action = "Edit Barang", "/barang/"+url.PathEscape(form.TagID)
	}
	return viewData(c, fiber.Map{
		"Title":    title,
		"Active":   "barang",
		"Mode":     mode,
		"Action":   action,
		"Form":     form,
		"Errors":   errs,
		"Statuses": requests.StatusBarang,
	})
}

// Index: daftar + pencarian (?q=).
func (BarangController) Index(c fiber.Ctx) error {
	q := strings.TrimSpace(c.Query("q"))

	ctx, cancel := dbCtx()
	defer cancel()

	list, err := store.GetBarang(ctx, q)
	if err != nil {
		return err
	}
	return c.Render("barang/index", viewData(c, fiber.Map{
		"Title":  "Kelola Barang",
		"Active": "barang",
		"Barang": list,
		"Q":      q,
	}), layoutApp)
}

func (BarangController) Create(c fiber.Ctx) error {
	form := requests.BarangRequest{Status: "aktif", Batch: "-"}
	return c.Render("barang/form", formView(c, "create", form, nil), layoutApp)
}

func (BarangController) Store(c fiber.Ctx) error {
	form := requests.BarangRequest{
		TagID:  c.FormValue("tag_id"),
		Nama:   c.FormValue("nama"),
		Batch:  c.FormValue("batch"),
		Lokasi: c.FormValue("lokasi"),
		Status: c.FormValue("status"),
	}
	form.Normalize()

	if errs := form.Validate(true); len(errs) > 0 {
		return c.Status(fiber.StatusUnprocessableEntity).
			Render("barang/form", formView(c, "create", form, errs), layoutApp)
	}

	ctx, cancel := dbCtx()
	defer cancel()

	err := store.CreateBarang(ctx, &models.Barang{
		TagID:  strings.Clone(form.TagID),
		Nama:   strings.Clone(form.Nama),
		Batch:  strings.Clone(form.Batch),
		Lokasi: strings.Clone(form.Lokasi),
		Status: form.Status,
	})
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		errs := map[string]string{"tag_id": "Tag ID sudah terdaftar."}
		return c.Status(fiber.StatusUnprocessableEntity).
			Render("barang/form", formView(c, "create", form, errs), layoutApp)
	}
	if err != nil {
		return err
	}

	setFlash(c, fmt.Sprintf("Barang %s berhasil ditambahkan.", form.TagID))
	return c.Redirect().Status(fiber.StatusSeeOther).To("/barang")
}

func (BarangController) Edit(c fiber.Ctx) error {
	ctx, cancel := dbCtx()
	defer cancel()

	b, err := store.FindBarang(ctx, tagParam(c))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fiber.NewError(fiber.StatusNotFound, "Barang tidak ditemukan")
	}
	if err != nil {
		return err
	}
	form := requests.BarangRequest{
		TagID: b.TagID, Nama: b.Nama, Batch: b.Batch, Lokasi: b.Lokasi, Status: b.Status,
	}
	return c.Render("barang/form", formView(c, "edit", form, nil), layoutApp)
}

func (BarangController) Update(c fiber.Ctx) error {
	tag := tagParam(c)
	form := requests.BarangRequest{
		TagID:  tag,
		Nama:   c.FormValue("nama"),
		Batch:  c.FormValue("batch"),
		Lokasi: c.FormValue("lokasi"),
		Status: c.FormValue("status"),
	}
	form.Normalize()

	if errs := form.Validate(false); len(errs) > 0 {
		return c.Status(fiber.StatusUnprocessableEntity).
			Render("barang/form", formView(c, "edit", form, errs), layoutApp)
	}

	ctx, cancel := dbCtx()
	defer cancel()

	err := store.UpdateBarang(ctx, tag, form.Nama, form.Batch, form.Lokasi, form.Status)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fiber.NewError(fiber.StatusNotFound, "Barang tidak ditemukan")
	}
	if err != nil {
		return err
	}

	setFlash(c, fmt.Sprintf("Barang %s berhasil diperbarui.", tag))
	return c.Redirect().Status(fiber.StatusSeeOther).To("/barang")
}

func (BarangController) Delete(c fiber.Ctx) error {
	tag := tagParam(c)

	ctx, cancel := dbCtx()
	defer cancel()

	err := store.DeleteBarang(ctx, tag)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fiber.NewError(fiber.StatusNotFound, "Barang tidak ditemukan")
	}
	if err != nil {
		return err
	}

	setFlash(c, fmt.Sprintf("Barang %s berhasil dihapus.", tag))
	return c.Redirect().Status(fiber.StatusSeeOther).To("/barang")
}
