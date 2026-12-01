# Smart Stock Dashboard (Go Fiber v3 + GORM + PostgreSQL)

## Menjalankan
1. Salin `.env` lama Anda ke folder ini (atau `cp .env.example .env`).
2. Pasang dependensi (sekali saja):

       go get github.com/gofiber/fiber/v3 github.com/gofiber/template/html/v3 gorm.io/gorm gorm.io/driver/postgres
       go mod tidy

3. Jalankan: `go run ./cmd/server` lalu buka http://localhost:8080

## Struktur
    cmd/server/main.go        titik masuk (urutan start sama dengan versi lama)
    config/                   baca .env
    database/                 koneksi GORM, SQL migrasi (sama persis), seeder operator
    routes/web.go, api.go     semua route (URL API tidak berubah)
    app/controllers/          auth, dashboard, api (IoT), barang (CRUD)
    app/middleware/           Auth, Guest, ShareData
    app/models/               model GORM -> tabel yang sudah ada
    app/requests/             validasi form barang
    app/store/                query database
    app/mqtt/                 bridge MQTT (logika tidak berubah)
    views/                    HTML (login, dashboard, layouts/, barang/)
    public/static/            app.js, style.css
