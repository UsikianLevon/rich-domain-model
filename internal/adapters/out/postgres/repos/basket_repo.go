package repos

import (
	"basket/internal/adapters/out/postgres/models"
	"basket/internal/core/domain/model/basket"
	ports "basket/internal/core/ports/basket"
	"context"
	"sync"

	"github.com/google/uuid"
)

var _ ports.BasketRepository = (*BasketRepository)(nil)

type BasketRepository struct {
	mu      sync.RWMutex
	baskets map[uuid.UUID]*models.BasketModel
}

func NewBasketRepository() *BasketRepository {
	return &BasketRepository{
		baskets: make(map[uuid.UUID]*models.BasketModel),
	}
}

func (r *BasketRepository) Add(ctx context.Context, b *basket.Basket) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	model := toBasketModel(b)
	r.baskets[b.ID()] = model
	return nil
}

func (r *BasketRepository) Get(ctx context.Context, basketID uuid.UUID) (*basket.Basket, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	model, exists := r.baskets[basketID]
	if !exists {
		return nil, nil
	}

	return toDomainBasket(model), nil
}

func (r *BasketRepository) Update(ctx context.Context, b *basket.Basket) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	model := toBasketModel(b)
	r.baskets[b.ID()] = model
	return nil
}

func toBasketModel(b *basket.Basket) *models.BasketModel {
	items := make([]*models.ItemModel, 0, len(b.Items()))
	for _, item := range b.Items() {
		items = append(items, &models.ItemModel{
			ID:          item.ID(),
			GoodID:      item.GoodID,
			Title:       item.Title(),
			Description: item.Description(),
			Price:       item.Price(),
			Quantity:    item.Quantity(),
			BasketID:    b.ID(),
		})
	}

	return &models.BasketModel{
		ID:      b.ID(),
		BuyerID: b.BuyerID(),
		Items:   items,
		Status:  string(b.Status()),
		Total:   b.Total(),
	}
}

func toDomainBasket(m *models.BasketModel) *basket.Basket {
	items := make([]*basket.Item, 0, len(m.Items))
	for _, item := range m.Items {
		items = append(items, basket.ReconstructItem(
			item.ID,
			item.GoodID,
			item.Title,
			item.Description,
			item.Price,
			item.Quantity,
		))
	}

	return basket.ReconstructBasket(
		m.ID,
		m.BuyerID,
		items,
		basket.Status(m.Status),
		m.Total,
	)
}
