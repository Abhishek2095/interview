package apperr

import "errors"

// Sentinel errors for type-checking with errors.Is.
var (
	ErrNotFound   = errors.New("not found")
	ErrValidation = errors.New("validation error")
)

// NotFoundError is a typed error wrapping ErrNotFound.
type NotFoundError struct {
	Resource string
}

func (e *NotFoundError) Error() string {
	return e.Resource + " not found"
}

func (e *NotFoundError) Unwrap() error { return ErrNotFound }

// NewNotFound creates a NotFoundError for the given resource.
func NewNotFound(resource string) error {
	return &NotFoundError{Resource: resource}
}

// ValidationError is a typed error wrapping ErrValidation.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func (e *ValidationError) Unwrap() error { return ErrValidation }

// NewValidation creates a ValidationError with the given message.
func NewValidation(msg string) error {
	return &ValidationError{Message: msg}
}
