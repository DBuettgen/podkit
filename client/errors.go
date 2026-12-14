package client

import (
	"encoding/json"
	"fmt"
	"strings"
)

// APIError represents an unsuccessful response from the Podman API.
type APIError struct {
	StatusCode int
	Method     string
	Path       string
	Message    string
	Cause      string
	Body       string
}

func (e *APIError) Error() string {
	message := e.Message

	if message == "" {
		message = e.Body
	}

	if e.Cause != "" && e.Cause != message {
		if message != "" {
			message += ": "
		}
		message += e.Cause
	}

	if message == "" {
		return fmt.Sprintf(
			"%s %s: status %d",
			e.Method, e.Path, e.StatusCode,
		)
	}

	return fmt.Sprintf(
		"%s %s: status %d: %s",
		e.Method, e.Path, e.StatusCode, message,
	)
}

func newAPIError(status int, method, path string, body []byte) *APIError {
	e := &APIError{
		StatusCode: status,
		Method:     method,
		Path:       path,
		Body:       strings.TrimSpace(string(body)),
	}

	var response struct {
		Message string `json:"message"`
		Cause   string `json:"cause"`
	}

	if json.Unmarshal(body, &response) == nil {
		e.Message = response.Message
		e.Cause = response.Cause
	}

	return e
}

// HTTPStatusCode returns the response status code.
func (e *APIError) HTTPStatusCode() int {
	return e.StatusCode
}
