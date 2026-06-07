package domain

import "errors"

// Domain-level sentinel errors mapped to HTTP responses by handlers.
var (
	ErrNotFound           = errors.New("resource not found")
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInsufficientStock  = errors.New("insufficient stock")
	ErrInvalidStatus      = errors.New("invalid order status")
	ErrForbidden          = errors.New("you do not have access to this resource")
	ErrEmptyOrder         = errors.New("order must contain at least one item")
)
