package mqtt

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"
	"smartstock-dashboard/app/models"
	"smartstock-dashboard/config"
	"smartstock-dashboard/database"
)

type Client struct {
	cfg      *config.Config
	client   paho.Client
	mu       sync.RWMutex
	lastData *models.Telemetri
	lastSave time.Time // kapan telemetri terakhir disimpan ke DB (untuk pembatasan)
	subs     []chan []byte
}

func New(cfg *config.Config) *Client {
	return &Client{cfg: cfg}
}

func (c *Client) Start(ctx context.Context) error {
	opts := paho.NewClientOptions()
	opts.AddBroker(c.cfg.MQTTBroker)
	opts.SetClientID(fmt.Sprintf("go-bridge-%d", time.Now().UnixNano()))
	opts.SetAutoReconnect(true)
	opts.SetConnectRetry(true)
	opts.SetConnectRetryInterval(5 * time.Second)
	opts.SetKeepAlive(30 * time.Second)
	opts.SetOnConnectHandler(func(client paho.Client) {
		log.Println("[mqtt] terhubung ke broker")
		c.subscribeAll()
	})
	opts.SetConnectionLostHandler(func(client paho.Client, err error) {
		log.Printf("[mqtt] koneksi hilang: %v\n", err)
	})

	c.client = paho.NewClient(opts)
	token := c.client.Connect()
	if token.Wait() && token.Error() != nil {
		return fmt.Errorf("gagal koneksi MQTT: %w", token.Error())
	}
	return nil
}

func (c *Client) subscribeAll() {
	base := c.cfg.MQTTBase
	topics := []string{
		base + "/data",
		base + "/event",
		base + "/status",
	}
	for _, t := range topics {
		topic := t
		token := c.client.Subscribe(topic, 0, func(client paho.Client, msg paho.Message) {
			c.handleMessage(topic, msg.Payload())
		})
		if token.Wait() && token.Error() != nil {
			log.Printf("[mqtt] gagal subscribe %s: %v\n", topic, token.Error())
		}
	}
}

func (c *Client) handleMessage(topic string, payload []byte) {
	log.Printf("[mqtt] pesan dari %s: %s\n", topic, string(payload))

	switch {
	case strings.HasSuffix(topic, "/data"):
		c.handleData(payload)
	case strings.HasSuffix(topic, "/event"):
		c.handleEvent(payload)
	case strings.HasSuffix(topic, "/status"):
		c.broadcast(payload)
	}
}

// Format JSON yang dikirim firmware ESP32 di topic /data
type dataESP struct {
	StokA     int     `json:"stokA"`
	StokB     int     `json:"stokB"`
	FillA     float64 `json:"fillA"`
	FillB     float64 `json:"fillB"`
	Pid1      float64 `json:"pid1"` // persen kecepatan konveyor
	Konveyor  bool    `json:"konveyor"`
	Gerbang   int     `json:"gerbang"` // sudut servo gerbang A-B (0 = tutup)
	Mode      string  `json:"mode"`
	Interlock string  `json:"interlock"` // "-" bila aman, atau mis. "A_MAX+B_SAFETY"
}

func (d dataESP) toTelemetri() models.Telemetri {
	konveyor := "OFF"
	if d.Konveyor {
		konveyor = "ON"
	}
	gerbang := "Tertutup"
	if d.Gerbang > 0 {
		gerbang = "Terbuka"
	}
	return models.Telemetri{
		Waktu:     time.Now(),
		StokA:     float64(d.StokA),
		StokB:     float64(d.StokB),
		FillA:     d.FillA,
		FillB:     d.FillB,
		OutA:      d.Pid1,
		OutB:      0,
		Mode:      strings.ToUpper(d.Mode),
		Konveyor:  konveyor,
		Pintu:     gerbang, // kolom "pintu" dipakai untuk status gerbang A-B
		Interlock: d.Interlock,
		Konsisten: true,
	}
}

func (c *Client) handleData(payload []byte) {
	var d dataESP
	if err := json.Unmarshal(payload, &d); err != nil {
		log.Printf("[mqtt] data JSON tidak valid: %v\n", err)
		return
	}
	t := d.toTelemetri()

	// Pembatasan simpan: bila TELEMETRI_INTERVAL_DETIK > 0, hanya simpan ke DB
	// sekali per interval. Dashboard realtime (SSE) tetap menerima semua data.
	if c.bolehSimpan(t.Waktu) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		err := database.DB.WithContext(ctx).Exec(`
			INSERT INTO telemetri (stok_a, stok_b, fill_a, fill_b, out_a, out_b, mode, konveyor, pintu, interlock, konsisten)
			VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
			t.StokA, t.StokB, t.FillA, t.FillB, t.OutA, t.OutB, t.Mode, t.Konveyor, t.Pintu, t.Interlock, t.Konsisten).Error
		if err != nil {
			log.Printf("[db] gagal simpan telemetri: %v\n", err)
		}
	}

	c.mu.Lock()
	c.lastData = &t
	c.mu.Unlock()

	// kirim ke browser dalam format snake_case (stok_a, fill_a, ...)
	out, _ := json.Marshal(t)
	c.broadcast(out)
}

// bolehSimpan menentukan apakah telemetri ini perlu ditulis ke database.
func (c *Client) bolehSimpan(now time.Time) bool {
	interval := time.Duration(c.cfg.TelemetriIntervalS) * time.Second
	c.mu.Lock()
	defer c.mu.Unlock()
	if interval > 0 && !c.lastSave.IsZero() && now.Sub(c.lastSave) < interval {
		return false
	}
	c.lastSave = now
	return true
}

func (c *Client) simpanAlarm(ctx context.Context, jenis, ruang string, nilai float64) {
	err := database.DB.WithContext(ctx).Exec(
		`INSERT INTO alarm (jenis, ruang, nilai) VALUES (?,?,?)`, jenis, ruang, nilai).Error
	if err != nil {
		log.Printf("[db] gagal simpan alarm: %v\n", err)
	}
}

// Event dari firmware: {"seq":..,"event":"A_MAX","ts":..,"detail":".."}
// Nama event: A_MAX, B_PENUH, REORDER, KONVEYOR_ON, KONVEYOR_OFF, RFID_TAG
func (c *Client) handleEvent(payload []byte) {
	var evt struct {
		Event  string `json:"event"`
		Detail string `json:"detail"`
	}
	if err := json.Unmarshal(payload, &evt); err != nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var stokB, fillB, stokA float64
	if last := c.LastData(); last != nil {
		stokA, stokB, fillB = last.StokA, last.StokB, last.FillB
	}

	switch evt.Event {
	case "A_MAX":
		c.simpanAlarm(ctx, "A_MAX", "A", stokA)
	case "B_PENUH":
		c.simpanAlarm(ctx, "B_PENUH", "B", fillB)
	case "REORDER":
		c.simpanAlarm(ctx, "REORDER", "B", stokB)
	case "RFID_TAG":
		// detail berformat "R1:UID" (nomor pembaca : UID tag)
		pembaca, uid := "R1", evt.Detail
		if i := strings.Index(evt.Detail, ":"); i >= 0 {
			pembaca, uid = evt.Detail[:i], evt.Detail[i+1:]
		}
		if uid != "" {
			lokasi := "Pembaca " + pembaca
			err := database.DB.WithContext(ctx).Exec(`
				INSERT INTO barang (tag_id, nama, batch, lokasi, status)
				VALUES (?, ?, '-', ?, 'aktif')
				ON DUPLICATE KEY UPDATE lokasi = ?, update_at = CURRENT_TIMESTAMP(3)`,
				uid, uid, lokasi, lokasi).Error
			if err != nil {
				log.Printf("[db] gagal simpan barang: %v\n", err)
			}
		}
	}

	c.broadcast(payload)
}

func (c *Client) broadcast(data []byte) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, ch := range c.subs {
		select {
		case ch <- data:
		default:
		}
	}
}

func (c *Client) Subscribe() chan []byte {
	ch := make(chan []byte, 10)
	c.mu.Lock()
	c.subs = append(c.subs, ch)
	c.mu.Unlock()
	return ch
}

func (c *Client) Unsubscribe(ch chan []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, s := range c.subs {
		if s == ch {
			c.subs = append(c.subs[:i], c.subs[i+1:]...)
			close(ch)
			return
		}
	}
}

func (c *Client) Publish(topic string, payload string) error {
	token := c.client.Publish(topic, 1, false, payload)
	token.Wait()
	return token.Error()
}

func (c *Client) LastData() *models.Telemetri {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.lastData
}