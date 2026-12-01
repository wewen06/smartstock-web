package store

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"smartstock-dashboard/app/models"
	"smartstock-dashboard/database"
)

func db(ctx context.Context) *gorm.DB { return database.DB.WithContext(ctx) }

// ---------- Telemetri (hanya dibaca; penulisan dilakukan oleh bridge MQTT) ----------

func GetTelemetriTerbaru(ctx context.Context) (*models.Telemetri, error) {
	var t models.Telemetri
	err := db(ctx).Order("waktu DESC").Take(&t).Error
	return &t, err
}

func GetTelemetriRange(ctx context.Context, dari, sampai time.Time) ([]models.Telemetri, error) {
	var list []models.Telemetri
	err := db(ctx).Where("waktu BETWEEN ? AND ?", dari, sampai).Order("waktu ASC").Find(&list).Error
	return list, err
}

// ---------- Alarm & perintah ----------

func GetAlarm(ctx context.Context, limit int) ([]models.Alarm, error) {
	var list []models.Alarm
	err := db(ctx).Order("waktu DESC").Limit(limit).Find(&list).Error
	return list, err
}

func CatatPerintah(ctx context.Context, operator, topik, nilai, hasil string) error {
	return db(ctx).Exec(
		"INSERT INTO perintah (`operator`, topik, nilai, hasil) VALUES (?,?,?,?)",
		operator, topik, nilai, hasil).Error
}

// ---------- Operator ----------

func FindOperator(ctx context.Context, username string) (*models.Operator, error) {
	var op models.Operator
	err := db(ctx).Where("username = ?", username).Take(&op).Error
	return &op, err
}

// ---------- Barang (CRUD) ----------

// escapeLike meng-escape karakter spesial LIKE agar pencarian "50%" tidak jadi wildcard.
func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

// GetBarang mengembalikan semua barang, atau yang cocok dengan q (tag, nama, atau lokasi).
func GetBarang(ctx context.Context, q string) ([]models.Barang, error) {
	var list []models.Barang
	tx := db(ctx).Order("update_at DESC")
	if q = strings.TrimSpace(q); q != "" {
		like := "%" + escapeLike(strings.ToLower(q)) + "%"
		tx = tx.Where("LOWER(tag_id) LIKE ? OR LOWER(nama) LIKE ? OR LOWER(lokasi) LIKE ?", like, like, like)
	}
	err := tx.Find(&list).Error
	return list, err
}

func FindBarang(ctx context.Context, tagID string) (*models.Barang, error) {
	var b models.Barang
	err := db(ctx).Where("tag_id = ?", tagID).Take(&b).Error
	return &b, err
}

// CreateBarang mengembalikan gorm.ErrDuplicatedKey bila tag_id sudah ada.
func CreateBarang(ctx context.Context, b *models.Barang) error {
	b.UpdateAt = time.Now()
	return db(ctx).Create(b).Error
}

// UpdateBarang mengubah data barang (tag_id tidak bisa diubah). Mengembalikan
// gorm.ErrRecordNotFound bila tag tidak ada.
func UpdateBarang(ctx context.Context, tagID string, nama, batch, lokasi, status string) error {
	res := db(ctx).Model(&models.Barang{}).Where("tag_id = ?", tagID).Updates(map[string]any{
		"nama":      nama,
		"batch":     batch,
		"lokasi":    lokasi,
		"status":    status,
		"update_at": time.Now(),
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// DeleteBarang menghapus permanen. Mengembalikan gorm.ErrRecordNotFound bila tidak ada.
func DeleteBarang(ctx context.Context, tagID string) error {
	res := db(ctx).Where("tag_id = ?", tagID).Delete(&models.Barang{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
