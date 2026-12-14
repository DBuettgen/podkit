package client

import (
	"fmt"
	"net/http"
	"os"
	"strings"
)

// Option configures a Client.
type Option func(*Client) error

// WithHost sets the Podman API endpoint.
func WithHost(host string) Option {
	return func(c *Client) error {
		if strings.TrimSpace(host) == "" {
			return fmt.Errorf("host must not be empty")
		}

		c.host = host
		return nil
	}
}

// WithVersion sets a fixed API version.
func WithVersion(version string) Option {
	return func(c *Client) error {
		version = strings.TrimPrefix(
			strings.TrimSpace(version), "v",
		)

		if version == "" {
			return fmt.Errorf("API version must not be empty")
		}

		c.version = version
		c.manualVersion = true

		return nil
	}
}

// WithAPIVersionNegotiation enables automatic API negotiation.
func WithAPIVersionNegotiation() Option {
	return func(c *Client) error {
		c.negotiate = true
		return nil
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) error {
		if httpClient == nil {
			return fmt.Errorf("HTTP client must not be nil")
		}

		c.httpClient = httpClient
		return nil
	}
}

// FromEnv configures the client from environment variables.
func FromEnv(c *Client) error {
	if host := os.Getenv("CONTAINER_HOST"); host != "" {
		if err := WithHost(host)(c); err != nil {
			return err
		}
	}

	if version := os.Getenv("PODMAN_API_VERSION"); version != "" {
		if err := WithVersion(version)(c); err != nil {
			return err
		}
	}

	return nil
}
