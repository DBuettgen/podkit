package client

import "net/url"

// escapePath escapes a value for use as a single URL path segment.
func escapePath(value string) string {
	switch value {
	case ".":
		return "%2E"
	case "..":
		return "%2E%2E"
	default:
		return url.PathEscape(value)
	}
}
