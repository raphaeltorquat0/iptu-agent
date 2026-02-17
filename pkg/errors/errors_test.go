package errors

import (
	"errors"
	"testing"
)

func TestError_Error(t *testing.T) {
	tests := []struct {
		name string
		err  *Error
		want string
	}{
		{
			name: "without wrapped error",
			err:  New(CodeValidation, "invalid input"),
			want: "[VALIDATION_ERROR] invalid input",
		},
		{
			name: "with wrapped error",
			err:  Wrap(CodeAPIError, "api failed", errors.New("connection refused")),
			want: "[API_ERROR] api failed: connection refused",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestError_Unwrap(t *testing.T) {
	inner := errors.New("inner error")
	err := Wrap(CodeAPIError, "outer", inner)

	if unwrapped := err.Unwrap(); unwrapped != inner {
		t.Errorf("Unwrap() = %v, want %v", unwrapped, inner)
	}
}

func TestError_WithContext(t *testing.T) {
	err := New(CodeNotFound, "not found").
		WithContext("id", "123").
		WithContext("type", "property")

	if err.Context["id"] != "123" {
		t.Error("expected context to contain id")
	}
	if err.Context["type"] != "property" {
		t.Error("expected context to contain type")
	}
}

func TestValidationError(t *testing.T) {
	err := ValidationError("field is required")

	if err.Code != CodeValidation {
		t.Errorf("Code = %v, want %v", err.Code, CodeValidation)
	}
}

func TestNotFoundError(t *testing.T) {
	err := NotFoundError("property", "123")

	if err.Code != CodeNotFound {
		t.Errorf("Code = %v, want %v", err.Code, CodeNotFound)
	}
	if err.Message != "property not found: 123" {
		t.Errorf("Message = %v", err.Message)
	}
}

func TestAPIError(t *testing.T) {
	inner := errors.New("timeout")
	err := APIError("request failed", inner)

	if err.Code != CodeAPIError {
		t.Errorf("Code = %v, want %v", err.Code, CodeAPIError)
	}
	if err.Err != inner {
		t.Error("expected wrapped error")
	}
}

func TestTimeoutError(t *testing.T) {
	err := TimeoutError("database query")

	if err.Code != CodeTimeout {
		t.Errorf("Code = %v, want %v", err.Code, CodeTimeout)
	}
}

func TestRateLimitError(t *testing.T) {
	err := RateLimitError()

	if err.Code != CodeRateLimit {
		t.Errorf("Code = %v, want %v", err.Code, CodeRateLimit)
	}
}

func TestIsCode(t *testing.T) {
	err := New(CodeValidation, "test")

	if !IsCode(err, CodeValidation) {
		t.Error("expected IsCode to return true")
	}
	if IsCode(err, CodeNotFound) {
		t.Error("expected IsCode to return false")
	}
}

func TestIsNotFound(t *testing.T) {
	notFound := NotFoundError("prop", "1")
	validation := ValidationError("err")

	if !IsNotFound(notFound) {
		t.Error("expected IsNotFound to return true")
	}
	if IsNotFound(validation) {
		t.Error("expected IsNotFound to return false")
	}
}

func TestIsValidation(t *testing.T) {
	validation := ValidationError("err")
	notFound := NotFoundError("prop", "1")

	if !IsValidation(validation) {
		t.Error("expected IsValidation to return true")
	}
	if IsValidation(notFound) {
		t.Error("expected IsValidation to return false")
	}
}

func TestIsTimeout(t *testing.T) {
	timeout := TimeoutError("op")
	validation := ValidationError("err")

	if !IsTimeout(timeout) {
		t.Error("expected IsTimeout to return true")
	}
	if IsTimeout(validation) {
		t.Error("expected IsTimeout to return false")
	}
}
