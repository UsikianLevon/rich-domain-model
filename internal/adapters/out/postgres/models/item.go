package models

import "github.com/google/uuid"

type ItemModel struct {
	ID          uuid.UUID
	GoodID      uuid.UUID
	Title       string
	Description string
	Price       float64
	Quantity    int
	BasketID    uuid.UUID
}
