package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/ORG/management-wifi-backend/internal/modules/customer/domain"
	"github.com/ORG/management-wifi-backend/internal/platform/httpx"
)

// customerRow adalah bentuk tabel. Tag GORM hanya boleh ada di sini.
type customerRow struct {
	ID        string `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Code      string `gorm:"default:(-)"` // diisi DB (PLG-0001)
	Name      string
	PhoneWA   string
	Address   string
	PackageID string `gorm:"type:uuid"`
	Status    string `gorm:"default:(-)"`
	CreatedAt time.Time
}

func (customerRow) TableName() string { return "customers" }

type PostgresRepo struct{ db *gorm.DB }

func NewPostgresRepo(db *gorm.DB) *PostgresRepo { return &PostgresRepo{db: db} }

func (r *PostgresRepo) Create(ctx context.Context, c *domain.Customer) error {
	row := customerRow{Name: c.Name, PhoneWA: c.PhoneWA, Address: c.Address,
		PackageID: c.PackageID, Status: string(c.Status)}
	if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
		return err
	}
	c.ID, c.Code, c.CreatedAt = row.ID, row.Code, row.CreatedAt
	return nil
}

func (r *PostgresRepo) GetByID(ctx context.Context, id string) (domain.Customer, error) {
	var row customerRow
	err := r.db.WithContext(ctx).First(&row, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Customer{}, httpx.ErrNotFound
	}
	if err != nil {
		return domain.Customer{}, err
	}
	return domain.Customer{ID: row.ID, Code: row.Code, Name: row.Name, PhoneWA: row.PhoneWA,
		Address: row.Address, PackageID: row.PackageID, Status: domain.Status(row.Status),
		CreatedAt: row.CreatedAt}, nil
}
