package kafka

import (
	ports "basket/internal/core/ports/basket"
	"basket/internal/pkg/ddd"
	"context"
	"fmt"
)

var _ ports.BasketProducer = (*BasketProducer)(nil)

// BasketProducer is a mock Kafka producer for publishing domain events
type BasketProducer struct {
	// kafka writer would be here
}

func NewBasketProducer() *BasketProducer {
	return &BasketProducer{}
}

func (p *BasketProducer) Publish(ctx context.Context, event ddd.DomainEvent) error {
	fmt.Printf("[KAFKA] Publishing event: %s (id: %s)\n", event.GetName(), event.GetID())
	return nil
}
