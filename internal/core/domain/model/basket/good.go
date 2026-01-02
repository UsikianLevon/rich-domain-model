package basket

import (
	"basket/internal/pkg/ddd"
	"basket/internal/pkg/errs"

	"github.com/google/uuid"
)

// Good is an aggregate representing a product that can be added to basket.
// This is a simplified version; in a real project it would likely be a separate bounded context.
type Good struct {
	baseAggregate *ddd.BaseAggregate[uuid.UUID]

	title       string
	description string
	price       float64
}

func NewGood(id uuid.UUID, title string, description string, price float64) (*Good, error) {
	if id == uuid.Nil {
		return nil, errs.NewValueIsRequiredError("id")
	}
	if title == "" {
		return nil, errs.NewValueIsRequiredError("title")
	}
	if price <= 0 {
		return nil, errs.NewValueIsOutOfRangeError("price", price, 0.01, nil)
	}

	return &Good{
		baseAggregate: ddd.NewBaseAggregate(id),
		title:         title,
		description:   description,
		price:         price,
	}, nil
}

func ReconstructGood(id uuid.UUID, title string, description string, price float64) *Good {
	return &Good{
		baseAggregate: ddd.NewBaseAggregate(id),
		title:         title,
		description:   description,
		price:         price,
	}
}

func (g *Good) ID() uuid.UUID {
	return g.baseAggregate.ID()
}

func (g *Good) Title() string {
	return g.title
}

func (g *Good) Description() string {
	return g.description
}

func (g *Good) Price() float64 {
	return g.price
}
