package application

import (
	"basket/internal/core/domain/model/basket"
	"basket/internal/core/domain/model/kernel"
	"basket/internal/pkg/ddd"
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type mockBasketRepo struct {
	add    func(ctx context.Context, b *basket.Basket) error
	get    func(ctx context.Context, basketID uuid.UUID) (*basket.Basket, error)
	update func(ctx context.Context, b *basket.Basket) error
}

func (m *mockBasketRepo) Add(ctx context.Context, b *basket.Basket) error {
	if m.add == nil {
		return nil
	}
	return m.add(ctx, b)
}

func (m *mockBasketRepo) Get(ctx context.Context, basketID uuid.UUID) (*basket.Basket, error) {
	if m.get == nil {
		return nil, nil
	}
	return m.get(ctx, basketID)
}

func (m *mockBasketRepo) Update(ctx context.Context, b *basket.Basket) error {
	if m.update == nil {
		return nil
	}
	return m.update(ctx, b)
}

type mockGoodRepo struct {
	get func(ctx context.Context, goodID uuid.UUID) (*basket.Good, error)
}

func (m *mockGoodRepo) Get(ctx context.Context, goodID uuid.UUID) (*basket.Good, error) {
	if m.get == nil {
		return nil, nil
	}
	return m.get(ctx, goodID)
}

type mockDiscountClient struct {
	discount *kernel.Discount
}

func (m *mockDiscountClient) GetDiscount(ctx context.Context, b *basket.Basket) (*kernel.Discount, error) {
	if m.discount == nil {
		return kernel.NoDiscount(), nil
	}
	return m.discount, nil
}

type mockBasketProducer struct {
	published []ddd.DomainEvent
}

func (m *mockBasketProducer) Publish(ctx context.Context, event ddd.DomainEvent) error {
	m.published = append(m.published, event)
	return nil
}

func TestBasketServiceCheckoutAppliesDiscount(t *testing.T) {
	ctx := context.Background()

	good := basket.ReconstructGood(uuid.New(), "Bread", "Fresh bread", 100)
	buyerID := uuid.New()
	b, _ := basket.NewBasket(buyerID)
	_ = b.ChangeItems(good, 1)
	discount, _ := kernel.NewDiscount(0.01)

	var captured *basket.Basket

	basketRepo := &mockBasketRepo{
		get: func(ctx context.Context, basketID uuid.UUID) (*basket.Basket, error) {
			return b, nil
		},
		update: func(ctx context.Context, updated *basket.Basket) error {
			captured = updated
			return nil
		},
	}

	discountClient := &mockDiscountClient{discount: discount}
	goodRepo := &mockGoodRepo{}
	producer := &mockBasketProducer{}

	service, err := NewBasketService(basketRepo, goodRepo, discountClient, producer)
	require.NoError(t, err)

	err = service.Checkout(ctx, b.ID())
	require.NoError(t, err)
	require.NotNil(t, captured)
	require.Equal(t, 99.0, captured.Total())
	require.Equal(t, basket.StatusConfirmed, captured.Status())
}

func TestBasketServiceCheckoutPublishesDomainEvent(t *testing.T) {
	ctx := context.Background()

	good := basket.ReconstructGood(uuid.New(), "Bread", "Fresh bread", 100)
	buyerID := uuid.New()
	b, _ := basket.NewBasket(buyerID)
	_ = b.ChangeItems(good, 1)

	basketRepo := &mockBasketRepo{
		get: func(ctx context.Context, basketID uuid.UUID) (*basket.Basket, error) {
			return b, nil
		},
		update: func(ctx context.Context, updated *basket.Basket) error {
			return nil
		},
	}

	discountClient := &mockDiscountClient{}
	goodRepo := &mockGoodRepo{}
	producer := &mockBasketProducer{}

	service, err := NewBasketService(basketRepo, goodRepo, discountClient, producer)
	require.NoError(t, err)

	err = service.Checkout(ctx, b.ID())
	require.NoError(t, err)
	require.Len(t, producer.published, 1)
	require.Equal(t, "BasketConfirmed", producer.published[0].GetName())
}

func TestBasketServiceCreateBasket(t *testing.T) {
	ctx := context.Background()

	var saved *basket.Basket
	basketRepo := &mockBasketRepo{
		add: func(ctx context.Context, b *basket.Basket) error {
			saved = b
			return nil
		},
	}

	service, err := NewBasketService(basketRepo, &mockGoodRepo{}, &mockDiscountClient{}, &mockBasketProducer{})
	require.NoError(t, err)

	buyerID := uuid.New()
	basketID, err := service.CreateBasket(ctx, buyerID)
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, basketID)
	require.NotNil(t, saved)
	require.Equal(t, buyerID, saved.BuyerID())
}
