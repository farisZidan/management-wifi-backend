package usecase

import (
	"context"

	"github.com/ORG/management-wifi-backend/internal/modules/customer/domain"
	"github.com/ORG/management-wifi-backend/internal/platform/eventbus"
)

const EventCustomerCreated = "customer.created"

type CustomerCreated struct {
	CustomerID string
}

type Publisher interface {
	Publish(ctx context.Context, e eventbus.Event) error
}

type Service struct {
	repo domain.Repository
	bus  Publisher
}

func NewService(repo domain.Repository, bus Publisher) *Service {
	return &Service{repo: repo, bus: bus}
}

type CreateCustomerInput struct {
	Name      string
	PhoneWA   string
	Address   string
	PackageID string
}

func (s *Service) CreateCustomer(ctx context.Context, in CreateCustomerInput) (domain.Customer, error) {
	c, err := domain.NewCustomer(in.Name, in.PhoneWA, in.Address, in.PackageID)
	if err != nil {
		return domain.Customer{}, err
	}
	if err := s.repo.Create(ctx, &c); err != nil {
		return domain.Customer{}, err
	}
	// billing mendengarkan event ini lalu membuat wallet (saldo 0)
	if err := s.bus.Publish(ctx, eventbus.Event{Name: EventCustomerCreated,
		Payload: CustomerCreated{CustomerID: c.ID}}); err != nil {
		return domain.Customer{}, err
	}
	return c, nil
}
