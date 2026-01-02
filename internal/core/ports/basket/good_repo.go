package basket

import (
	"basket/internal/core/domain/model/basket"
	"context"

	"github.com/google/uuid"
)

// GoodRepository is a port for fetching goods
type GoodRepository interface {
	Get(ctx context.Context, goodID uuid.UUID) (*basket.Good, error)
}
