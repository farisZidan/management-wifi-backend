package domain

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/ORG/management-wifi-backend/internal/platform/httpx"
)

type Status string

const (
	StatusProspek Status = "prospek"
	StatusAktif   Status = "aktif"
)

// Customer adalah entity. Tidak ada tag GORM/Gin di sini.
type Customer struct {
	ID        string
	Code      string
	Name      string
	PhoneWA   string
	Address   string
	PackageID string
	Status    Status
	CreatedAt time.Time
}

// NewCustomer berisi aturan bisnis pembuatan pelanggan.
func NewCustomer(name, phone, address, packageID string) (Customer, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Customer{}, fmt.Errorf("%w: nama wajib diisi", httpx.ErrValidation)
	}
	if !strings.HasPrefix(phone, "62") {
		return Customer{}, fmt.Errorf("%w: nomor WA harus diawali 62", httpx.ErrValidation)
	}
	return Customer{Name: name, PhoneWA: phone, Address: address,
		PackageID: packageID, Status: StatusProspek}, nil
}

// Repository didefinisikan di domain, diimplementasikan di folder repository.
type Repository interface {
	Create(ctx context.Context, c *Customer) error
	GetByID(ctx context.Context, id string) (Customer, error)
}
