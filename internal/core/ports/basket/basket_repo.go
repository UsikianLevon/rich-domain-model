package basket

import (
	"basket/internal/core/domain/model/basket"
	"context"

	"github.com/google/uuid"
)

// BasketRepository is a port for basket persistence.
// Adapters implement this interface.
type BasketRepository interface {
	Add(ctx context.Context, b *basket.Basket) error
	Get(ctx context.Context, basketID uuid.UUID) (*basket.Basket, error)
	Update(ctx context.Context, b *basket.Basket) error
}
