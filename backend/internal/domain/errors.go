package domain

import (
	"errors"
	"fmt"
)

// Sentinel errors used across layers. The transport layer maps these to HTTP
// status codes, so neither the service nor the repository layer needs to know
// anything about HTTP.
var (
	// ErrNotFound indicates a requested entity does not exist.
	ErrNotFound = errors.New("not found")
	// ErrConflict indicates a uniqueness / state conflict (e.g. duplicate code).
	ErrConflict = errors.New("conflict")
)

// ValidationError represents an invalid client request. The transport layer
// renders it as HTTP 422 with the contained field-level messages.
type ValidationError struct {
	// Fields maps a field name to a human-readable problem description.
	Fields map[string]string
	msg    string
}

func (e *ValidationError) Error() string {
	if e.msg != "" {
		return e.msg
	}
	return "validation failed"
}

// NewValidation builds a ValidationError from alternating field/message pairs.
//
//	NewValidation("last_name", "is required", "sex", "is invalid")
func NewValidation(pairs ...string) *ValidationError {
	ve := &ValidationError{Fields: map[string]string{}, msg: "validation failed"}
	for i := 0; i+1 < len(pairs); i += 2 {
		ve.Fields[pairs[i]] = pairs[i+1]
	}
	return ve
}

// Add records an additional field error and returns the receiver for chaining.
func (e *ValidationError) Add(field, message string) *ValidationError {
	if e.Fields == nil {
		e.Fields = map[string]string{}
	}
	e.Fields[field] = message
	return e
}

// HasErrors reports whether any field-level problems were recorded.
func (e *ValidationError) HasErrors() bool { return len(e.Fields) > 0 }

// AsValidation returns the *ValidationError if err wraps one.
func AsValidation(err error) (*ValidationError, bool) {
	var ve *ValidationError
	if errors.As(err, &ve) {
		return ve, true
	}
	return nil, false
}

// Errorf is a small helper for wrapping repository errors with context.
func Errorf(format string, args ...any) error {
	return fmt.Errorf(format, args...)
}
