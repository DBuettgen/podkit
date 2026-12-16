package apiclient

import "net/url"

// EscapePath escapes a value for use as a single URL path segment.
func EscapePath(value string) string {
	switch value {
	case ".":
		return "%2E"
	case "..":
		return "%2E%2E"
	default:
		return url.PathEscape(value)
	}
}
