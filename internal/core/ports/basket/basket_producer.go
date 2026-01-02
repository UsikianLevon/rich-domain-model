package basket

import (
	"basket/internal/pkg/ddd"
	"context"
)

// BasketProducer is a port for publishing domain events
type BasketProducer interface {
	Publish(ctx context.Context, event ddd.DomainEvent) error
}
