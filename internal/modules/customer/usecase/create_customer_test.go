package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/ORG/management-wifi-backend/internal/modules/customer/domain"
	"github.com/ORG/management-wifi-backend/internal/modules/customer/usecase"
	"github.com/ORG/management-wifi-backend/internal/platform/eventbus"
	"github.com/ORG/management-wifi-backend/internal/platform/httpx"
)

type fakeRepo struct{ saved []domain.Customer }

func (f *fakeRepo) Create(_ context.Context, c *domain.Customer) error {
	c.ID = "cst-1"
	f.saved = append(f.saved, *c)
	return nil
}
func (f *fakeRepo) GetByID(context.Context, string) (domain.Customer, error) {
	return domain.Customer{}, httpx.ErrNotFound
}

func TestCreateCustomer_PublishesEvent(t *testing.T) {
	repo := &fakeRepo{}
	bus := eventbus.New()
	var got string
	bus.Subscribe(usecase.EventCustomerCreated, func(_ context.Context, e eventbus.Event) error {
		got = e.Payload.(usecase.CustomerCreated).CustomerID
		return nil
	})
	svc := usecase.NewService(repo, bus)

	c, err := svc.CreateCustomer(context.Background(), usecase.CreateCustomerInput{
		Name: "Budi", PhoneWA: "6281234567890", PackageID: "pkg-10mbps"})
	if err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}
	if c.Status != domain.StatusProspek || got != "cst-1" {
		t.Fatalf("status=%s event=%s", c.Status, got)
	}
}

func TestCreateCustomer_RejectsBadPhone(t *testing.T) {
	svc := usecase.NewService(&fakeRepo{}, eventbus.New())
	_, err := svc.CreateCustomer(context.Background(), usecase.CreateCustomerInput{
		Name: "Budi", PhoneWA: "0812"})
	if !errors.Is(err, httpx.ErrValidation) {
		t.Fatalf("harus VALIDATION_ERROR, dapat %v", err)
	}
}
