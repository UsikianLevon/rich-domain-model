package basket

import "errors"

var (
	ErrHasAlreadyBeenIssues            = errors.New("basket has already been issued")
	ErrHasAlreadyBeenIssuedError       = errors.New("basket has already been issued")
	ErrItemsShouldNotBeEmptyError      = errors.New("items should not be empty")
	ErrTotalShouldBeGreaterThanZeroError = errors.New("total should be greater than zero")
)

