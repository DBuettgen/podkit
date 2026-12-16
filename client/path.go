package client

import "github.com/dbuettgen/podkit/internal/apiclient"

// escapePath escapes a value for use as a single URL path segment.
func escapePath(value string) string {
	return apiclient.EscapePath(value)
}
