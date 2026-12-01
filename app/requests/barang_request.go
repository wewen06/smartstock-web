package requests

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// BarangRequest mirip Form Request di Laravel: menampung input dan memvalidasinya.
type BarangRequest struct {
	TagID  string
	Nama   string
	Batch  string
	Lokasi string
	Status string
}

var tagPattern = regexp.MustCompile(`^[A-Za-z0-9:_.\-]+$`)

// StatusBarang adalah daftar status yang diizinkan. "aktif" sama dengan nilai yang
// ditulis otomatis oleh pembaca RFID, jadi tampilan dashboard tidak berubah.
var StatusBarang = []string{"aktif", "nonaktif"}

// Normalize membuang spasi di awal/akhir dan mengisi default.
func (r *BarangRequest) Normalize() {
	r.TagID = strings.TrimSpace(r.TagID)
	r.Nama = strings.TrimSpace(r.Nama)
	r.Batch = strings.TrimSpace(r.Batch)
	r.Lokasi = strings.TrimSpace(r.Lokasi)
	r.Status = strings.TrimSpace(strings.ToLower(r.Status))
	if r.Batch == "" {
		r.Batch = "-"
	}
	if r.Status == "" {
		r.Status = "aktif"
	}
}

// Validate mengembalikan map field -> pesan error (kosong bila valid).
// validateTag=false dipakai saat edit, karena tag_id tidak bisa diubah.
func (r BarangRequest) Validate(validateTag bool) map[string]string {
	errs := map[string]string{}

	if validateTag {
		switch {
		case r.TagID == "":
			errs["tag_id"] = "Tag ID wajib diisi."
		case utf8.RuneCountInString(r.TagID) > 64:
			errs["tag_id"] = "Tag ID maksimal 64 karakter."
		case !tagPattern.MatchString(r.TagID):
			errs["tag_id"] = "Tag ID hanya boleh huruf, angka, titik dua, titik, garis bawah, dan strip."
		}
	}

	if r.Nama == "" {
		errs["nama"] = "Nama barang wajib diisi."
	} else if utf8.RuneCountInString(r.Nama) > 100 {
		errs["nama"] = "Nama maksimal 100 karakter."
	}

	if utf8.RuneCountInString(r.Batch) > 50 {
		errs["batch"] = "Batch maksimal 50 karakter."
	}

	if r.Lokasi == "" {
		errs["lokasi"] = "Lokasi wajib diisi."
	} else if utf8.RuneCountInString(r.Lokasi) > 100 {
		errs["lokasi"] = "Lokasi maksimal 100 karakter."
	}

	ok := false
	for _, s := range StatusBarang {
		if r.Status == s {
			ok = true
		}
	}
	if !ok {
		errs["status"] = "Status harus aktif atau nonaktif."
	}

	return errs
}
