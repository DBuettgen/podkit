package apiclient

import (
	"context"
	"io"
	"net/http"
	"net/url"
)

// Backend provides the shared HTTP operations required by
// native Libpod resource clients.
type Backend interface {
	Get(
		ctx context.Context,
		path string,
		query url.Values,
	) (*http.Response, error)

	Post(
		ctx context.Context,
		path string,
		query url.Values,
		body any,
	) (*http.Response, error)

	Delete(
		ctx context.Context,
		path string,
		query url.Values,
	) (*http.Response, error)

	DoJSON(
		ctx context.Context,
		method string,
		path string,
		query url.Values,
		body any,
	) (*http.Response, error)

	DoRequest(
		ctx context.Context,
		method string,
		path string,
		query url.Values,
		body io.Reader,
		headers http.Header,
		versioned bool,
	) (*http.Response, error)

	CheckResponse(resp *http.Response) error

	DecodeResponse(resp *http.Response, dst any) error

	CloseResponse(resp *http.Response) error
}
