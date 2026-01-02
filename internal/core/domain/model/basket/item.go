package basket

import (
	"basket/internal/pkg/ddd"
	"basket/internal/pkg/errs"

	"github.com/google/uuid"
)

type Item struct {
	baseEntity *ddd.BaseEntity[uuid.UUID]

	GoodID      uuid.UUID
	title       string
	description string
	price       float64
	quantity    int
}

func NewItem(good *Good, quantity int) (*Item, error) {
	if good == nil {
		return nil, errs.NewValueIsRequiredError("good")
	}
	if quantity <= 0 {
		return nil, errs.NewValueIsOutOfRangeError("quantity", quantity, 1, nil)
	}

	return &Item{
		baseEntity:  ddd.NewBaseEntity(uuid.New()),
		GoodID:      good.ID(),
		title:       good.Title(),
		description: good.Description(),
		price:       good.Price(),
		quantity:    quantity,
	}, nil
}

func ReconstructItem(id uuid.UUID, goodID uuid.UUID, title string, description string, price float64, quantity int) *Item {
	return &Item{
		baseEntity:  ddd.NewBaseEntity(id),
		GoodID:      goodID,
		title:       title,
		description: description,
		price:       price,
		quantity:    quantity,
	}
}

func (i *Item) ID() uuid.UUID {
	return i.baseEntity.ID()
}

func (i *Item) Title() string {
	return i.title
}

func (i *Item) Description() string {
	return i.description
}

func (i *Item) Price() float64 {
	return i.price
}

func (i *Item) Quantity() int {
	return i.quantity
}

func (i *Item) Total() float64 {
	return i.price * float64(i.quantity)
}

func (i *Item) setQuantity(quantity int) error {
	if quantity <= 0 {
		return errs.NewValueIsOutOfRangeError("quantity", quantity, 1, nil)
	}
	i.quantity = quantity
	return nil
}
