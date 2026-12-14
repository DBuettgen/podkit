package errdefs

import (
	"errors"
	"net/http"
)

type statusCoder interface {
	HTTPStatusCode() int
}

func hasStatus(err error, status int) bool {
	var e statusCoder
	return errors.As(err, &e) &&
		e.HTTPStatusCode() == status
}

// IsNotFound reports whether the requested resource does not exist.
func IsNotFound(err error) bool {
	return hasStatus(err, http.StatusNotFound)
}

// IsConflict reports whether the request conflicts with the resource state.
func IsConflict(err error) bool {
	return hasStatus(err, http.StatusConflict)
}

// IsUnauthorized reports whether authentication is required.
func IsUnauthorized(err error) bool {
	return hasStatus(err, http.StatusUnauthorized)
}

// IsForbidden reports whether access was denied.
func IsForbidden(err error) bool {
	return hasStatus(err, http.StatusForbidden)
}

// IsInvalidParameter reports whether the server rejected the request as invalid.
func IsInvalidParameter(err error) bool {
	return hasStatus(err, http.StatusBadRequest)
}

// IsSystem reports whether the server returned a 5xx response.
func IsSystem(err error) bool {
	var e statusCoder

	if !errors.As(err, &e) {
		return false
	}

	status := e.HTTPStatusCode()
	return status >= 500 && status < 600
}

func IsNotModified(err error) bool {
	return hasStatus(err, 304)
}
