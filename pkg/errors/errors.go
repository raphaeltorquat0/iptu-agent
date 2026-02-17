// Package errors provides typed errors with context for the IPTU agent.
package errors

import (
	"errors"
	"fmt"
)

// Error codes for categorization.
type Code string

const (
	CodeValidation     Code = "VALIDATION_ERROR"
	CodeNotFound       Code = "NOT_FOUND"
	CodeAPIError       Code = "API_ERROR"
	CodeTimeout        Code = "TIMEOUT"
	CodeRateLimit      Code = "RATE_LIMIT"
	CodeInternal       Code = "INTERNAL_ERROR"
	CodeConfiguration  Code = "CONFIG_ERROR"
)

// Error is a structured error with code and context.
type Error struct {
	Code    Code
	Message string
	Err     error
	Context map[string]any
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Unwrap returns the wrapped error.
func (e *Error) Unwrap() error {
	return e.Err
}

// WithContext adds context to the error.
func (e *Error) WithContext(key string, value any) *Error {
	if e.Context == nil {
		e.Context = make(map[string]any)
	}
	e.Context[key] = value
	return e
}

// New creates a new Error.
func New(code Code, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
	}
}

// Wrap wraps an existing error with code and message.
func Wrap(code Code, message string, err error) *Error {
	return &Error{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// Common error constructors.

// ValidationError creates a validation error.
func ValidationError(message string) *Error {
	return New(CodeValidation, message)
}

// NotFoundError creates a not found error.
func NotFoundError(resource, identifier string) *Error {
	return New(CodeNotFound, fmt.Sprintf("%s not found: %s", resource, identifier))
}

// APIError creates an API error.
func APIError(message string, err error) *Error {
	return Wrap(CodeAPIError, message, err)
}

// TimeoutError creates a timeout error.
func TimeoutError(operation string) *Error {
	return New(CodeTimeout, fmt.Sprintf("timeout during %s", operation))
}

// RateLimitError creates a rate limit error.
func RateLimitError() *Error {
	return New(CodeRateLimit, "rate limit exceeded")
}

// ConfigError creates a configuration error.
func ConfigError(message string) *Error {
	return New(CodeConfiguration, message)
}

// IsCode checks if an error has a specific code.
func IsCode(err error, code Code) bool {
	var e *Error
	if errors.As(err, &e) {
		return e.Code == code
	}
	return false
}

// IsNotFound checks if an error is a not found error.
func IsNotFound(err error) bool {
	return IsCode(err, CodeNotFound)
}

// IsValidation checks if an error is a validation error.
func IsValidation(err error) bool {
	return IsCode(err, CodeValidation)
}

// IsTimeout checks if an error is a timeout error.
func IsTimeout(err error) bool {
	return IsCode(err, CodeTimeout)
}
