package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func (c *Client) buildURL(
	path string,
	query url.Values,
	versioned bool,
) string {
	base := strings.TrimRight(c.baseURL.String(), "/")

	if versioned {
		base += "/v" + c.ClientVersion()
	}

	base += "/" + strings.TrimLeft(path, "/")

	if len(query) > 0 {
		base += "?" + query.Encode()
	}

	return base
}

func (c *Client) doRequest(
	ctx context.Context,
	method string,
	path string,
	query url.Values,
	body io.Reader,
	headers http.Header,
	versioned bool,
) (*http.Response, error) {
	if versioned && c.negotiate {
		if err := c.NegotiateAPIVersion(ctx); err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequestWithContext(
		ctx,
		method,
		c.buildURL(path, query, versioned),
		body,
	)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}

	for key, values := range headers {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", method, path, err)
	}

	return resp, nil
}

func (c *Client) doJSON(
	ctx context.Context,
	method string,
	path string,
	query url.Values,
	body any,
) (*http.Response, error) {
	var reader io.Reader

	headers := make(http.Header)
	headers.Set("Accept", "application/json")

	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encode request body: %w", err)
		}

		reader = bytes.NewReader(data)
		headers.Set("Content-Type", "application/json")
	}

	return c.doRequest(
		ctx,
		method,
		path,
		query,
		reader,
		headers,
		true,
	)
}

func (c *Client) get(
	ctx context.Context,
	path string,
	query url.Values,
) (*http.Response, error) {
	return c.doJSON(ctx, http.MethodGet, path, query, nil)
}

func (c *Client) post(
	ctx context.Context,
	path string,
	query url.Values,
	body any,
) (*http.Response, error) {
	return c.doJSON(ctx, http.MethodPost, path, query, body)
}

func (c *Client) delete(
	ctx context.Context,
	path string,
	query url.Values,
) (*http.Response, error) {
	return c.doJSON(ctx, http.MethodDelete, path, query, nil)
}
