package domain

import (
	"errors"
	"fmt"
)

var (
	ErrUnauthorized     = errors.New("unauthorized")
	ErrForbidden        = errors.New("forbidden")
	ErrNotFound         = errors.New("not found")
	ErrConflict         = errors.New("conflict")
	ErrDisallowedTarget = errors.New("target host is not allowlisted")
)

// ValidationError carries field-level validation failures for structured API responses.
type ValidationError struct {
	Message string
	Fields  map[string]string
}

func (e *ValidationError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("validation failed: %v", e.Fields)
}

func NewValidationError(message string, fields map[string]string) error {
	return &ValidationError{
		Message: message,
		Fields:  fields,
	}
}
