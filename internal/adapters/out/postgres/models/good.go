package models

import "github.com/google/uuid"

type GoodModel struct {
	ID          uuid.UUID
	Title       string
	Description string
	Price       float64
}
