package itop

import (
	"errors"
	"fmt"
)

// Standard iTop REST API status codes returned in JSON responses.
const (
	CodeOK               = 0
	CodeUnauthorized     = 1
	CodeMissingParameter = 2
	CodeInvalidData      = 3
	CodeInternalError    = 4
	CodeUnsupported      = 5
	CodeInvalidOperation = 100
)

// Sentinel errors mapped from iTop REST status codes and client-level conditions.
var (
	ErrUnauthorized     = errors.New("itop: unauthorized")
	ErrMissingParameter = errors.New("itop: missing parameter")
	ErrInvalidData      = errors.New("itop: invalid data")
	ErrInternalError    = errors.New("itop: internal error")
	ErrUnsupported      = errors.New("itop: unsupported operation")
	ErrInvalidOperation = errors.New("itop: invalid operation")
	ErrNotFound         = errors.New("itop: object not found")
	ErrMultipleObjects  = errors.New("itop: multiple objects found when expecting one")
)

func sentinelForCode(code int) error {
	switch code {
	case CodeUnauthorized:
		return ErrUnauthorized
	case CodeMissingParameter:
		return ErrMissingParameter
	case CodeInvalidData:
		return ErrInvalidData
	case CodeInternalError:
		return ErrInternalError
	case CodeUnsupported:
		return ErrUnsupported
	case CodeInvalidOperation:
		return ErrInvalidOperation
	default:
		return nil
	}
}

// APIError represents an operation-level error returned by iTop (code != 0).
type APIError struct {
	Operation string
	Code      int
	Message   string
}

// Error formats the APIError for display.
func (e *APIError) Error() string {
	if e.Operation != "" {
		return fmt.Sprintf("itop %s error (code %d): %s", e.Operation, e.Code, e.Message)
	}
	return fmt.Sprintf("itop error (code %d): %s", e.Code, e.Message)
}

// Unwrap returns the matching sentinel error for standard iTop codes, if any.
func (e *APIError) Unwrap() error {
	return sentinelForCode(e.Code)
}

// ObjectError represents an object-level error returned inside iTop's objects map.
type ObjectError struct {
	Class   string
	Key     ID
	Code    int
	Message string
}

// Error formats the ObjectError for display.
func (e *ObjectError) Error() string {
	return fmt.Sprintf("itop object %s::%s error (code %d): %s", e.Class, e.Key.String(), e.Code, e.Message)
}

// Unwrap returns the matching sentinel error for standard iTop codes, if any.
func (e *ObjectError) Unwrap() error {
	return sentinelForCode(e.Code)
}
