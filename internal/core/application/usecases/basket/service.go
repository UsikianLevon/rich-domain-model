package application

import (
	"basket/internal/core/domain/model/basket"
	basketPorts "basket/internal/core/ports/basket"
	discountPorts "basket/internal/core/ports/discount"
	"basket/internal/pkg/errs"
	"context"

	"github.com/google/uuid"
)

type BasketDTO struct {
	ID      uuid.UUID
	BuyerID uuid.UUID
	Status  string
	Total   float64
	Items   []ItemDTO
}

type ItemDTO struct {
	ID          uuid.UUID
	GoodID      uuid.UUID
	Title       string
	Description string
	Price       float64
	Quantity    int
}

type BasketService interface {
	CreateBasket(ctx context.Context, buyerId uuid.UUID) (uuid.UUID, error)
	GetBasket(ctx context.Context, basketId uuid.UUID) (*BasketDTO, error)
	ChangeItems(ctx context.Context, basketId uuid.UUID, goodId uuid.UUID, quantity int) error
	Checkout(ctx context.Context, basketId uuid.UUID) error
}

var _ BasketService = (*basketService)(nil)

type basketService struct {
	basketRepo     basketPorts.BasketRepository
	goodsRepo      basketPorts.GoodRepository
	discountClient discountPorts.DiscountClient
	producer       basketPorts.BasketProducer
}

func NewBasketService(
	basketRepo basketPorts.BasketRepository,
	goodsRepo basketPorts.GoodRepository,
	discountClient discountPorts.DiscountClient,
	producer basketPorts.BasketProducer,
) (BasketService, error) {
	return &basketService{
		basketRepo:     basketRepo,
		goodsRepo:      goodsRepo,
		discountClient: discountClient,
		producer:       producer,
	}, nil
}

func (s *basketService) CreateBasket(ctx context.Context, buyerId uuid.UUID) (uuid.UUID, error) {
	b, err := basket.NewBasket(buyerId)
	if err != nil {
		return uuid.Nil, err
	}

	err = s.basketRepo.Add(ctx, b)
	if err != nil {
		return uuid.Nil, err
	}

	return b.ID(), nil
}

func (s *basketService) GetBasket(ctx context.Context, basketId uuid.UUID) (*BasketDTO, error) {
	b, err := s.basketRepo.Get(ctx, basketId)
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, errs.NewObjectNotFoundError("basket", basketId.String())
	}

	return toBasketDTO(b), nil
}

// ChangeItems adds or updates items in the basket.
// Business logic is encapsulated in the Basket aggregate.
func (s *basketService) ChangeItems(ctx context.Context, basketId uuid.UUID, goodId uuid.UUID, quantity int) error {
	good, err := s.goodsRepo.Get(ctx, goodId)
	if err != nil {
		return err
	}
	if good == nil {
		return errs.NewObjectNotFoundError("good", goodId.String())
	}

	b, err := s.basketRepo.Get(ctx, basketId)
	if err != nil {
		return err
	}
	if b == nil {
		return errs.NewObjectNotFoundError("basket", basketId.String())
	}

	// all business logic is in the aggregate
	err = b.ChangeItems(good, quantity)
	if err != nil {
		return err
	}

	err = s.basketRepo.Update(ctx, b)
	if err != nil {
		return err
	}

	return nil
}

func (s *basketService) Checkout(ctx context.Context, basketId uuid.UUID) error {
	b, err := s.basketRepo.Get(ctx, basketId)
	if err != nil {
		return err
	}
	if b == nil {
		return errs.NewObjectNotFoundError("basket", basketId.String())
	}

	discount, err := s.discountClient.GetDiscount(ctx, b)
	if err != nil {
		return err
	}

	// checkout logic is in the aggregate, domain event is raised there
	err = b.Checkout(discount)
	if err != nil {
		return err
	}

	err = s.basketRepo.Update(ctx, b)
	if err != nil {
		return err
	}

	// publish domain events
	for _, event := range b.GetDomainEvents() {
		if err := s.producer.Publish(ctx, event); err != nil {
			// log error but don't fail the operation
			// in a real project outbox pattern would be used here
			continue
		}
	}
	b.ClearDomainEvents()

	return nil
}

func toBasketDTO(b *basket.Basket) *BasketDTO {
	items := make([]ItemDTO, 0, len(b.Items()))
	for _, item := range b.Items() {
		items = append(items, ItemDTO{
			ID:          item.ID(),
			GoodID:      item.GoodID,
			Title:       item.Title(),
			Description: item.Description(),
			Price:       item.Price(),
			Quantity:    item.Quantity(),
		})
	}

	return &BasketDTO{
		ID:      b.ID(),
		BuyerID: b.BuyerID(),
		Status:  b.Status().String(),
		Total:   b.Total(),
		Items:   items,
	}
}
