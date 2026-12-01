package controllers

import (
	"bufio"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"smartstock-dashboard/app/mqtt"
	"smartstock-dashboard/app/store"
	"smartstock-dashboard/config"
)

type APIController struct {
	cfg  *config.Config
	mqtt *mqtt.Client
}

func NewAPIController(cfg *config.Config, m *mqtt.Client) *APIController {
	return &APIController{cfg: cfg, mqtt: m}
}

// allowedCmd adalah daftar perintah yang boleh dikirim ke perangkat (whitelist).
// Isinya sama dengan tombol yang ada di dashboard. Bila firmware menerima perintah
// lain, tambahkan di sini. Nilai di luar daftar ditolak sebelum menyentuh MQTT.
var allowedCmd = map[string]map[string]bool{
	"mode":     {"manual": true, "auto": true},
	"konveyor": {"on": true, "off": true},
}

func (a *APIController) StokTerkini(c fiber.Ctx) error {
	ctx, cancel := dbCtx()
	defer cancel()

	t, err := store.GetTelemetriTerbaru(ctx)
	if err != nil {
		return jsonError(c, fiber.StatusNotFound, "data belum tersedia")
	}
	return c.JSON(t)
}

func (a *APIController) TelemetriRange(c fiber.Ctx) error {
	dari := time.Now().Add(-24 * time.Hour)
	sampai := time.Now()
	if s := c.Query("dari"); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			dari = t
		}
	}
	if s := c.Query("sampai"); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			sampai = t
		}
	}

	ctx, cancel := dbCtx()
	defer cancel()

	list, err := store.GetTelemetriRange(ctx, dari, sampai)
	if err != nil {
		return jsonError(c, fiber.StatusInternalServerError, "gagal membaca telemetri")
	}
	return c.JSON(list)
}

// BarangList: JSON daftar barang untuk tabel RFID di dashboard (URL & format tetap).
func (a *APIController) BarangList(c fiber.Ctx) error {
	ctx, cancel := dbCtx()
	defer cancel()

	list, err := store.GetBarang(ctx, "")
	if err != nil {
		return jsonError(c, fiber.StatusInternalServerError, "gagal membaca barang")
	}
	return c.JSON(list)
}

func (a *APIController) AlarmList(c fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit"))
	if limit <= 0 {
		limit = 20
	}
	if limit > 500 {
		limit = 500
	}

	ctx, cancel := dbCtx()
	defer cancel()

	list, err := store.GetAlarm(ctx, limit)
	if err != nil {
		return jsonError(c, fiber.StatusInternalServerError, "gagal membaca alarm")
	}
	return c.JSON(list)
}

type CmdRequest struct {
	Topik string `json:"topik"`
	Nilai string `json:"nilai"`
}

// KirimPerintah mem-publish perintah ke topik {MQTT_BASE}/cmd/{topik}, sama seperti
// sebelumnya, tetapi hanya untuk topik dan nilai yang ada di whitelist.
func (a *APIController) KirimPerintah(c fiber.Ctx) error {
	var req CmdRequest
	if err := c.Bind().JSON(&req); err != nil {
		return jsonError(c, fiber.StatusBadRequest, "format JSON tidak valid")
	}
	topik := strings.TrimSpace(req.Topik)
	nilai := strings.ToLower(strings.TrimSpace(req.Nilai))

	if topik == "" {
		return jsonError(c, fiber.StatusBadRequest, "topik wajib diisi")
	}
	nilaiBoleh, topikDikenal := allowedCmd[topik]
	if !topikDikenal || !nilaiBoleh[nilai] {
		return jsonError(c, fiber.StatusBadRequest, "perintah tidak dikenal")
	}

	username, _ := c.Locals("username").(string)
	topic := a.cfg.MQTTBase + "/cmd/" + topik
	err := a.mqtt.Publish(topic, nilai)

	hasil := "terkirim"
	if err != nil {
		hasil = "gagal: " + err.Error()
	}

	ctx, cancel := dbCtx()
	defer cancel()
	_ = store.CatatPerintah(ctx, username, topik, nilai, hasil)

	if err != nil {
		return jsonError(c, fiber.StatusInternalServerError, "gagal mengirim ke perangkat")
	}
	return c.JSON(fiber.Map{"status": "ok", "topik": topik, "nilai": nilai})
}

// Stream adalah Server-Sent Events: meneruskan data/event/status MQTT ke browser.
func (a *APIController) Stream(c fiber.Ctx) error {
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("X-Accel-Buffering", "no") // agar Nginx tidak menahan (buffering) stream

	return c.SendStreamWriter(func(w *bufio.Writer) {
		ch := a.mqtt.Subscribe()
		defer a.mqtt.Unsubscribe(ch)

		// kirim data terakhir supaya dashboard langsung terisi
		if last := a.mqtt.LastData(); last != nil {
			if data, err := json.Marshal(last); err == nil {
				fmt.Fprintf(w, "data: %s\n\n", data)
				if err := w.Flush(); err != nil {
					return
				}
			}
		}

		// heartbeat: menjaga koneksi tetap hidup dan membuat koneksi putus cepat terdeteksi
		heartbeat := time.NewTicker(20 * time.Second)
		defer heartbeat.Stop()

		for {
			select {
			case msg, ok := <-ch:
				if !ok {
					return
				}
				fmt.Fprintf(w, "data: %s\n\n", msg)
				if err := w.Flush(); err != nil {
					return // browser sudah menutup koneksi
				}
			case <-heartbeat.C:
				fmt.Fprint(w, ": ping\n\n")
				if err := w.Flush(); err != nil {
					return
				}
			}
		}
	})
}
