package transport

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"
)

// New creates an HTTP transport for the given endpoint.
func New(endpoint *url.URL) (*http.Transport, error) {
	dialer := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	tr := &http.Transport{
		DialContext:           dialer.DialContext,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: time.Second,
		ForceAttemptHTTP2:     true,
	}

	switch endpoint.Scheme {
	case "unix":
		if endpoint.Path == "" {
			return nil, fmt.Errorf("unix socket path is empty")
		}

		socketPath := endpoint.Path

		tr.DialContext = func(
			ctx context.Context,
			_, _ string,
		) (net.Conn, error) {
			return dialer.DialContext(
				ctx,
				"unix",
				socketPath,
			)
		}

		tr.DisableCompression = true
		tr.ForceAttemptHTTP2 = false

	case "tcp", "http", "https":
		if endpoint.Host == "" {
			return nil, fmt.Errorf("endpoint host is empty")
		}

	default:
		return nil, fmt.Errorf(
			"unsupported transport scheme: %s",
			endpoint.Scheme,
		)
	}

	return tr, nil
}
