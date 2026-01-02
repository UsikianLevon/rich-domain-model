package models

import "github.com/google/uuid"

type BasketModel struct {
	ID      uuid.UUID
	BuyerID uuid.UUID
	Items   []*ItemModel
	Status  string
	Total   float64
}
