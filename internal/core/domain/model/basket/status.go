package basket

// Status is a value object representing basket status
type Status string

const (
	StatusCreated   Status = "created"
	StatusConfirmed Status = "confirmed"
)

func (s Status) IsValid() bool {
	switch s {
	case StatusCreated, StatusConfirmed:
		return true
	}
	return false
}

func (s Status) String() string {
	return string(s)
}
