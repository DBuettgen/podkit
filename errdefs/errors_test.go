package errdefs_test

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/dbuettgen/podkit"
	"github.com/dbuettgen/podkit/errdefs"
)

func TestErrorClassification(t *testing.T) {
	tests := []struct {
		name  string
		check func(error) bool
		code  int
		want  bool
	}{
		{
			"not found",
			errdefs.IsNotFound,
			http.StatusNotFound,
			true,
		},
		{
			"conflict",
			errdefs.IsConflict,
			http.StatusConflict,
			true,
		},
		{
			"unauthorized",
			errdefs.IsUnauthorized,
			http.StatusUnauthorized,
			true,
		},
		{
			"forbidden",
			errdefs.IsForbidden,
			http.StatusForbidden,
			true,
		},
		{
			"invalid parameter",
			errdefs.IsInvalidParameter,
			http.StatusBadRequest,
			true,
		},
		{
			"not modified",
			errdefs.IsNotModified,
			http.StatusNotModified,
			true,
		},
		{
			"internal server error",
			errdefs.IsSystem,
			http.StatusInternalServerError,
			true,
		},
		{
			"service unavailable",
			errdefs.IsSystem,
			http.StatusServiceUnavailable,
			true,
		},
		{
			"not a system error",
			errdefs.IsSystem,
			http.StatusNotFound,
			false,
		},
		{
			"not a conflict",
			errdefs.IsConflict,
			http.StatusBadRequest,
			false,
		},
		{
			"not a not found error",
			errdefs.IsNotFound,
			http.StatusOK,
			false,
		},
		{
			"not a not modified error",
			errdefs.IsNotModified,
			http.StatusNotFound,
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := &podkit.APIError{
				StatusCode: tt.code,
			}

			if got := tt.check(err); got != tt.want {
				t.Errorf(
					"classification = %v, want %v",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestWrappedError(t *testing.T) {
	tests := []struct {
		name  string
		check func(error) bool
		code  int
	}{
		{
			"not found",
			errdefs.IsNotFound,
			http.StatusNotFound,
		},
		{
			"not modified",
			errdefs.IsNotModified,
			http.StatusNotModified,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := fmt.Errorf("container operation: %w", &podkit.APIError{
				StatusCode: tt.code,
			})

			if !tt.check(err) {
				t.Error("wrapped error was not classified")
			}
		})
	}
}

func TestUnclassifiedErrors(t *testing.T) {
	checks := []struct {
		name  string
		check func(error) bool
	}{
		{"not found", errdefs.IsNotFound},
		{"conflict", errdefs.IsConflict},
		{"unauthorized", errdefs.IsUnauthorized},
		{"forbidden", errdefs.IsForbidden},
		{"invalid parameter", errdefs.IsInvalidParameter},
		{"not modified", errdefs.IsNotModified},
		{"system", errdefs.IsSystem},
	}

	for _, tt := range checks {
		t.Run(tt.name, func(t *testing.T) {
			if tt.check(nil) {
				t.Error("nil error was classified")
			}

			if tt.check(errors.New("generic error")) {
				t.Error("generic error was classified")
			}
		})
	}
}
