package discount

import (
	"basket/internal/core/domain/model/basket"
	"basket/internal/core/domain/model/kernel"
	ports "basket/internal/core/ports/discount"
	"context"
)

var _ ports.DiscountClient = (*Client)(nil)

// Client is a mock gRPC client for discount service
type Client struct {
	// grpc connection would be here
}

func NewDiscountClient() *Client {
	return &Client{}
}

func (c *Client) GetDiscount(ctx context.Context, b *basket.Basket) (*kernel.Discount, error) {
	if b != nil && b.GetTotal() > 1000 {
		discount, _ := kernel.NewDiscount(0.1)
		return discount, nil
	}

	return kernel.NoDiscount(), nil
}
