package order

import "errors"

var (
	ErrNotFound        = errors.New("order not found")
	ErrItemNotFound    = errors.New("one or more items not found")
	ErrItemUnavailable = errors.New("one or more items are unavailable")
	ErrInvalidStatus   = errors.New("invalid status transition")
)

type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string { return e.Message }

func ErrValidation(msg string) ValidationError {
	return ValidationError{Message: msg}
}
