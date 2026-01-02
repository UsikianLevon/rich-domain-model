package discount

import (
	"basket/internal/core/domain/model/basket"
	"basket/internal/core/domain/model/kernel"
	"context"
)

// DiscountClient is a port for fetching discounts.
// Implementation may use gRPC, REST or cache.
type DiscountClient interface {
	GetDiscount(ctx context.Context, b *basket.Basket) (*kernel.Discount, error)
}
