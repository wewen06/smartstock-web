package models

import "time"

// Semua model memetakan tabel yang SUDAH ADA (nama tabel, nama kolom, dan tag JSON
// tidak berubah), sehingga data IoT lama dan format SSE ke browser tetap sama.

type Telemetri struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	Waktu     time.Time `json:"waktu"`
	StokA     float64   `json:"stok_a"`
	StokB     float64   `json:"stok_b"`
	FillA     float64   `json:"fill_a"`
	FillB     float64   `json:"fill_b"`
	OutA      float64   `json:"out_a"`
	OutB      float64   `json:"out_b"`
	Mode      string    `json:"mode"`
	Konveyor  string    `json:"konveyor"`
	Pintu     string    `json:"pintu"`
	Interlock string    `json:"interlock"`
	Konsisten bool      `json:"konsisten"`
}

func (Telemetri) TableName() string { return "telemetri" }

type Barang struct {
	TagID    string    `json:"tag_id" gorm:"column:tag_id;primaryKey"`
	Nama     string    `json:"nama"`
	Batch    string    `json:"batch"`
	Lokasi   string    `json:"lokasi"`
	Status   string    `json:"status"`
	UpdateAt time.Time `json:"update_at" gorm:"column:update_at;autoUpdateTime"`
}

func (Barang) TableName() string { return "barang" }

type Alarm struct {
	ID     int64     `json:"id" gorm:"primaryKey"`
	Jenis  string    `json:"jenis"`
	Ruang  string    `json:"ruang"`
	Nilai  float64   `json:"nilai"`
	Waktu  time.Time `json:"waktu"`
	Status string    `json:"status"`
}

func (Alarm) TableName() string { return "alarm" }

type Perintah struct {
	ID       int64     `json:"id" gorm:"primaryKey"`
	Waktu    time.Time `json:"waktu"`
	Operator string    `json:"operator"`
	Topik    string    `json:"topik"`
	Nilai    string    `json:"nilai"`
	Hasil    string    `json:"hasil"`
}

func (Perintah) TableName() string { return "perintah" }

type Operator struct {
	ID           int64  `json:"id" gorm:"primaryKey"`
	Username     string `json:"username"`
	PasswordHash string `json:"-" gorm:"column:password_hash"`
}

func (Operator) TableName() string { return "operator" }
