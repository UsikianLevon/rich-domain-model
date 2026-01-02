package kernel

import "basket/internal/pkg/errs"

// Discount is a value object for discounts, shared across bounded contexts
type Discount struct {
	value float64
}

func NewDiscount(value float64) (*Discount, error) {
	if value < 0 || value > 1 {
		return nil, errs.NewValueIsOutOfRangeError("value", value, 0, 1)
	}
	return &Discount{value: value}, nil
}

func NoDiscount() *Discount {
	return &Discount{value: 0}
}

func (d *Discount) Value() float64 {
	return d.value
}

func (d *Discount) IsValid() bool {
	return d != nil && d.value >= 0 && d.value <= 1
}

func (d *Discount) Apply(total float64) (float64, error) {
	if total < 0 {
		return 0, errs.NewValueIsOutOfRangeError("total", total, 0, total)
	}
	if !d.IsValid() {
		return 0, errs.NewValueIsRequiredError("discount")
	}
	return total - (total * d.value), nil
}
