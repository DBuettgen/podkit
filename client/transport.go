package client

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/dbuettgen/podkit/internal/transport"
)

func (c *Client) configureTransport() error {
	endpoint, err := url.Parse(c.host)
	if err != nil {
		return fmt.Errorf("parse host: %w", err)
	}

	if endpoint.User != nil ||
		endpoint.RawQuery != "" ||
		endpoint.Fragment != "" {
		return fmt.Errorf("invalid Podman endpoint")
	}

	switch endpoint.Scheme {
	case "unix":
		if endpoint.Path == "" || endpoint.Host != "" {
			return fmt.Errorf("invalid unix socket endpoint")
		}

		c.baseURL = &url.URL{
			Scheme: "http",
			Host:   "localhost",
		}

	case "tcp", "http", "https":
		if endpoint.Host == "" {
			return fmt.Errorf("endpoint host is empty")
		}

		c.baseURL = &url.URL{
			Scheme: endpoint.Scheme,
			Host:   endpoint.Host,
			Path:   endpoint.Path,
		}

		if endpoint.Scheme == "tcp" {
			c.baseURL.Scheme = "http"
		}

	default:
		return fmt.Errorf(
			"unsupported host scheme: %s",
			endpoint.Scheme,
		)
	}

	if c.httpClient != nil {
		return nil
	}

	tr, err := transport.New(endpoint)
	if err != nil {
		return fmt.Errorf("configure transport: %w", err)
	}

	c.httpClient = &http.Client{
		Transport: tr,
	}

	return nil
}
