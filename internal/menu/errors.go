package menu

import "errors"

var ErrNotFound = errors.New("menu item not found")

type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string { return e.Message }

func ErrValidation(msg string) ValidationError {
	return ValidationError{Message: msg}
}
