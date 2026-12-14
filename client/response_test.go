package client

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type trackedBody struct {
	io.Reader
	closed bool
}

func (b *trackedBody) Close() error {
	b.closed = true
	return nil
}

func newTestResponse(
	status int,
	content string,
) (*http.Response, *trackedBody) {
	body := &trackedBody{
		Reader: strings.NewReader(content),
	}

	req, _ := http.NewRequest(
		http.MethodGet,
		"http://localhost/test",
		nil,
	)

	return &http.Response{
		StatusCode: status,
		Body:       body,
		Request:    req,
	}, body
}

func TestCheckResponseSuccess(t *testing.T) {
	resp, body := newTestResponse(http.StatusOK, "{}")
	defer body.Close()

	if err := checkResponse(resp); err != nil {
		t.Fatal(err)
	}

	if body.closed {
		t.Error("successful response body was closed")
	}
}

func TestCheckResponseError(t *testing.T) {
	resp, body := newTestResponse(
		http.StatusNotFound,
		`{"message":"container not found"}`,
	)

	err := checkResponse(resp)

	var apiErr *APIError

	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %v", err)
	}

	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("unexpected status: %d", apiErr.StatusCode)
	}

	if apiErr.Message != "container not found" {
		t.Errorf("unexpected message: %q", apiErr.Message)
	}

	if !body.closed {
		t.Error("error response body was not closed")
	}
}

func TestCheckResponseBodyLimit(t *testing.T) {
	content := strings.Repeat("x", maxErrorBodySize*2)

	resp, body := newTestResponse(
		http.StatusInternalServerError,
		content,
	)

	err := checkResponse(resp)

	var apiErr *APIError

	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %v", err)
	}

	if got := len(apiErr.Body); got != maxErrorBodySize {
		t.Errorf("body size = %d, want %d", got, maxErrorBodySize)
	}

	if !body.closed {
		t.Error("response body was not closed")
	}
}

func TestDecodeResponse(t *testing.T) {
	resp, body := newTestResponse(
		http.StatusOK,
		`{"id":"abc123"}`,
	)

	var result struct {
		ID string `json:"id"`
	}

	if err := decodeResponse(resp, &result); err != nil {
		t.Fatal(err)
	}

	if result.ID != "abc123" {
		t.Errorf("unexpected ID: %q", result.ID)
	}

	if !body.closed {
		t.Error("response body was not closed")
	}
}

func TestDecodeResponseInvalidJSON(t *testing.T) {
	resp, body := newTestResponse(
		http.StatusOK,
		"invalid JSON",
	)

	var result map[string]any

	if err := decodeResponse(resp, &result); err == nil {
		t.Fatal("expected decoding error")
	}

	if !body.closed {
		t.Error("response body was not closed")
	}
}

func TestDecodeResponseNoContent(t *testing.T) {
	resp, body := newTestResponse(
		http.StatusNoContent,
		"",
	)

	var result map[string]any

	if err := decodeResponse(resp, &result); err != nil {
		t.Fatal(err)
	}

	if !body.closed {
		t.Error("response body was not closed")
	}
}

func TestDecodeResponseNilDestination(t *testing.T) {
	resp, body := newTestResponse(
		http.StatusOK,
		"response content",
	)

	if err := decodeResponse(resp, nil); err != nil {
		t.Fatal(err)
	}

	if !body.closed {
		t.Error("response body was not closed")
	}
}

func TestCloseResponse(t *testing.T) {
	resp, body := newTestResponse(
		http.StatusOK,
		"response content",
	)

	if err := closeResponse(resp); err != nil {
		t.Fatal(err)
	}

	if !body.closed {
		t.Error("response body was not closed")
	}
}
