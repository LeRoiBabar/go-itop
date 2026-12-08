package itop_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/LeRoiBabar/go-itop"
)

func TestAPIError_SentinelMatching(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		code     int
		sentinel error
	}{
		{name: "unauthorized", code: itop.CodeUnauthorized, sentinel: itop.ErrUnauthorized},
		{name: "missing parameter", code: itop.CodeMissingParameter, sentinel: itop.ErrMissingParameter},
		{name: "invalid data", code: itop.CodeInvalidData, sentinel: itop.ErrInvalidData},
		{name: "internal error", code: itop.CodeInternalError, sentinel: itop.ErrInternalError},
		{name: "unsupported", code: itop.CodeUnsupported, sentinel: itop.ErrUnsupported},
		{name: "invalid operation", code: itop.CodeInvalidOperation, sentinel: itop.ErrInvalidOperation},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := &itop.APIError{
				Operation: "core/get",
				Code:      tc.code,
				Message:   "something went wrong",
			}

			if !errors.Is(err, tc.sentinel) {
				t.Errorf("expected errors.Is(%v, %v) to be true", err, tc.sentinel)
			}

			var apiErr *itop.APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected errors.As to match *itop.APIError")
			}

			if !strings.Contains(err.Error(), "core/get") || !strings.Contains(err.Error(), "something went wrong") {
				t.Errorf("unexpected error string: %q", err.Error())
			}
		})
	}
}

func TestObjectError_Formatting(t *testing.T) {
	t.Parallel()

	err := &itop.ObjectError{
		Class:   "UserRequest",
		Key:     itop.NewID(99),
		Code:    itop.CodeInvalidData,
		Message: "Missing mandatory field: title",
	}

	if !errors.Is(err, itop.ErrInvalidData) {
		t.Errorf("expected ObjectError to match ErrInvalidData")
	}

	msg := err.Error()
	if !strings.Contains(msg, "UserRequest::99") || !strings.Contains(msg, "Missing mandatory field: title") {
		t.Errorf("unexpected ObjectError string: %q", msg)
	}
}
