package basket

import (
	"basket/internal/core/domain/model/kernel"
	"basket/internal/pkg/ddd"
	"basket/internal/pkg/errs"

	"github.com/google/uuid"
)

type Basket struct {
	baseAggregate *ddd.BaseAggregate[uuid.UUID]

	buyerId uuid.UUID
	items   []*Item
	status  Status
	total   float64
}

func NewBasket(buyerId uuid.UUID) (*Basket, error) {
	if buyerId == uuid.Nil {
		return nil, errs.NewValueIsRequiredError("buyerId")
	}
	return &Basket{
		baseAggregate: ddd.NewBaseAggregate[uuid.UUID](uuid.New()),

		buyerId: buyerId,
		items:   make([]*Item, 0),
		status:  StatusCreated,
	}, nil
}

func ReconstructBasket(id uuid.UUID, buyerId uuid.UUID, items []*Item, status Status, total float64) *Basket {
	return &Basket{
		baseAggregate: ddd.NewBaseAggregate[uuid.UUID](id),
		buyerId:       buyerId,
		items:         items,
		status:        status,
		total:         total,
	}
}

func (b *Basket) ID() uuid.UUID {
	return b.baseAggregate.ID()
}

func (b *Basket) Equal(other *Basket) bool {
	return b.baseAggregate.Equal(other.baseAggregate)
}

func (b *Basket) ClearDomainEvents() {
	b.baseAggregate.ClearDomainEvents()
}

func (b *Basket) GetDomainEvents() []ddd.DomainEvent {
	return b.baseAggregate.GetDomainEvents()
}

func (b *Basket) RaiseDomainEvent(event ddd.DomainEvent) {
	b.baseAggregate.RaiseDomainEvent(event)
}

func (b *Basket) BuyerID() uuid.UUID {
	return b.buyerId
}

func (b *Basket) Items() []*Item {
	return b.items
}

func (b *Basket) Status() Status {
	return b.status
}

func (b *Basket) Total() float64 {
	return b.total
}

func (b *Basket) GetTotal() float64 {
	var total float64
	for _, item := range b.items {
		if item != nil {
			total += item.Total()
		}
	}
	return total
}

func (b *Basket) ChangeItems(good *Good, quantity int) error {
	if b.status == StatusConfirmed {
		return ErrHasAlreadyBeenIssues
	}
	if good == nil {
		return errs.NewValueIsRequiredError("good")
	}

	item, index, err := b.findItemByGoodId(good.ID())
	if err != nil {
		return err
	}

	if item != nil {
		if quantity == 0 {
			err := b.removeItem(index)
			if err != nil {
				return err
			}
		} else {
			err := item.setQuantity(quantity)
			if err != nil {
				return err
			}
		}
	} else {
		if quantity <= 0 {
			return errs.NewValueIsOutOfRangeError("quantity", quantity, 1, nil)
		}
		newItem, err := NewItem(good, quantity)
		if err != nil {
			return err
		}
		err = b.addItem(newItem)
		if err != nil {
			return err
		}
	}

	b.total = b.GetTotal()
	return nil
}

func (b *Basket) Checkout(discount *kernel.Discount) error {
	if !b.status.IsValid() {
		return errs.NewValueIsRequiredError("status")
	}

	if b.status == StatusConfirmed {
		return ErrHasAlreadyBeenIssuedError
	}

	if len(b.items) <= 0 {
		return ErrItemsShouldNotBeEmptyError
	}

	if !discount.IsValid() {
		return errs.NewValueIsRequiredError("discount")
	}

	total := b.GetTotal()
	if total <= 0 {
		return ErrTotalShouldBeGreaterThanZeroError
	}

	totalWithDiscount, err := discount.Apply(total)
	if err != nil {
		return err
	}

	b.total = totalWithDiscount
	b.status = StatusConfirmed
	b.baseAggregate.RaiseDomainEvent(NewBasketConfirmedEvent(b))

	return nil
}

func (b *Basket) FindItemByGoodId(goodId uuid.UUID) (*Item, int, error) {
	if goodId == uuid.Nil {
		return nil, -1, errs.NewValueIsRequiredError("goodId")
	}
	return b.findItemByGoodId(goodId)
}

func (b *Basket) findItemByGoodId(goodId uuid.UUID) (*Item, int, error) {
	for index, item := range b.items {
		if item != nil && item.GoodID == goodId {
			return item, index, nil
		}
	}
	return nil, -1, nil
}

func (b *Basket) addItem(item *Item) error {
	if item == nil {
		return errs.NewValueIsRequiredError("item")
	}
	b.items = append(b.items, item)
	return nil
}

func (b *Basket) removeItem(index int) error {
	if index < 0 || index >= len(b.items) {
		return errs.NewValueIsOutOfRangeError("index", index, 0, len(b.items))
	}
	b.items = append(b.items[:index], b.items[index+1:]...)
	return nil
}
