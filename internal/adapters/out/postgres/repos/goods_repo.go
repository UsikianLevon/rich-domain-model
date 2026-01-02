package repos

import (
	"basket/internal/adapters/out/postgres/models"
	"basket/internal/core/domain/model/basket"
	ports "basket/internal/core/ports/basket"
	"context"
	"sync"

	"github.com/google/uuid"
)

var _ ports.GoodRepository = (*GoodRepository)(nil)

type GoodRepository struct {
	mu    sync.RWMutex
	goods map[uuid.UUID]*models.GoodModel
}

func NewGoodRepository() *GoodRepository {
	return &GoodRepository{
		goods: make(map[uuid.UUID]*models.GoodModel),
	}
}

func (r *GoodRepository) Get(ctx context.Context, goodID uuid.UUID) (*basket.Good, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	model, exists := r.goods[goodID]
	if !exists {
		return nil, nil
	}

	return toDomainGood(model), nil
}

func toDomainGood(m *models.GoodModel) *basket.Good {
	return basket.ReconstructGood(m.ID, m.Title, m.Description, m.Price)
}
