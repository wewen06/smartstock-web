# Smart Stock Dashboard (Go Fiber v3 + GORM + MySQL)

## Menjalankan
1. Siapkan database MySQL 8+ / MariaDB 10.6+ (cukup jalankan sekali):

       mysql -u root -p < database/mysql_setup.sql

2. `cp .env.example .env`, lalu sesuaikan DB_USER / DB_PASSWORD / DB_NAME (DB_PORT default 3306).
3. Pasang dependensi (sekali saja): `go mod tidy`
4. Jalankan: `go run ./cmd/server` lalu buka http://localhost:8080

Tabel dibuat otomatis saat server pertama kali jalan.

## Struktur
    cmd/server/main.go        titik masuk (urutan start sama dengan versi lama)
    config/                   baca .env
    database/                 koneksi GORM (MySQL), SQL migrasi, seeder operator, mysql_setup.sql
    routes/web.go, api.go     semua route (URL API tidak berubah)
    app/controllers/          auth, dashboard, api (IoT), barang (CRUD)
    app/middleware/           Auth, Guest, ShareData
    app/models/               model GORM -> tabel yang sudah ada
    app/requests/             validasi form barang
    app/store/                query database
    app/mqtt/                 bridge MQTT (logika tidak berubah)
    views/                    HTML (login, dashboard, layouts/, barang/)
    public/static/            app.js, style.css
