package basket

import (
	"github.com/google/uuid"
)

// BasketConfirmedEvent is a domain event raised when basket is confirmed
type BasketConfirmedEvent struct {
	basketID uuid.UUID
	buyerID  uuid.UUID
	total    float64
}

func NewBasketConfirmedEvent(b *Basket) *BasketConfirmedEvent {
	return &BasketConfirmedEvent{
		basketID: b.ID(),
		buyerID:  b.BuyerID(),
		total:    b.Total(),
	}
}

func (e *BasketConfirmedEvent) GetID() uuid.UUID {
	return e.basketID
}

func (e *BasketConfirmedEvent) GetName() string {
	return "BasketConfirmed"
}

func (e *BasketConfirmedEvent) BasketID() uuid.UUID {
	return e.basketID
}

func (e *BasketConfirmedEvent) BuyerID() uuid.UUID {
	return e.buyerID
}

func (e *BasketConfirmedEvent) Total() float64 {
	return e.total
}
