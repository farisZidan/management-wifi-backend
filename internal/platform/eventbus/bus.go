package eventbus

import (
	"context"
	"sync"
)

// Event adalah pesan antar modul, contoh: "customer.created".
type Event struct {
	Name    string
	Payload any
}

type Handler func(ctx context.Context, e Event) error

// Bus in-process sederhana (sinkron). Cukup untuk modular monolith.
type Bus struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
}

func New() *Bus { return &Bus{handlers: map[string][]Handler{}} }

func (b *Bus) Subscribe(name string, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[name] = append(b.handlers[name], h)
}

func (b *Bus) Publish(ctx context.Context, e Event) error {
	b.mu.RLock()
	hs := b.handlers[e.Name]
	b.mu.RUnlock()
	for _, h := range hs {
		if err := h(ctx, e); err != nil {
			return err
		}
	}
	return nil
}
