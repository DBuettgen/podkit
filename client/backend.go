package client

import (
	"context"
	"io"
	"net/http"
	"net/url"

	"github.com/dbuettgen/podkit/internal/apiclient"
)

// resourceBackend exposes the shared client infrastructure
// to native Libpod resource clients.
type resourceBackend struct {
	client *Client
}

// Ensure that the adapter satisfies the shared backend contract.
var _ apiclient.Backend = (*resourceBackend)(nil)

func (b *resourceBackend) Get(
	ctx context.Context,
	path string,
	query url.Values,
) (*http.Response, error) {
	return b.client.get(ctx, path, query)
}

func (b *resourceBackend) Post(
	ctx context.Context,
	path string,
	query url.Values,
	body any,
) (*http.Response, error) {
	return b.client.post(ctx, path, query, body)
}

func (b *resourceBackend) Delete(
	ctx context.Context,
	path string,
	query url.Values,
) (*http.Response, error) {
	return b.client.delete(ctx, path, query)
}

func (b *resourceBackend) DoJSON(
	ctx context.Context,
	method string,
	path string,
	query url.Values,
	body any,
) (*http.Response, error) {
	return b.client.doJSON(ctx, method, path, query, body)
}

func (b *resourceBackend) DoRequest(
	ctx context.Context,
	method string,
	path string,
	query url.Values,
	body io.Reader,
	headers http.Header,
	versioned bool,
) (*http.Response, error) {
	return b.client.doRequest(
		ctx,
		method,
		path,
		query,
		body,
		headers,
		versioned,
	)
}

func (b *resourceBackend) CheckResponse(
	resp *http.Response,
) error {
	return checkResponse(resp)
}

func (b *resourceBackend) DecodeResponse(
	resp *http.Response,
	dst any,
) error {
	return decodeResponse(resp, dst)
}

func (b *resourceBackend) CloseResponse(
	resp *http.Response,
) error {
	return closeResponse(resp)
}

func (c *Client) resourceBackend() apiclient.Backend {
	return &resourceBackend{
		client: c,
	}
}
