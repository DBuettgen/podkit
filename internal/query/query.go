package query

import (
	"net/url"
	"strconv"

	"github.com/dbuettgen/podkit/api/types/filters"
)

// SetString sets a non-empty string parameter.
func SetString(q url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
}

// SetBool sets a boolean parameter.
func SetBool(q url.Values, key string, value bool) {
	q.Set(key, strconv.FormatBool(value))
}

// SetOptionalBool sets a boolean parameter if provided.
func SetOptionalBool(q url.Values, key string, value *bool) {
	if value != nil {
		SetBool(q, key, *value)
	}
}

// SetInt sets an integer parameter.
func SetInt(q url.Values, key string, value int) {
	q.Set(key, strconv.Itoa(value))
}

// SetOptionalInt sets an integer parameter if provided.
func SetOptionalInt(q url.Values, key string, value *int) {
	if value != nil {
		SetInt(q, key, *value)
	}
}

// SetInt64 sets a signed 64-bit integer parameter.
func SetInt64(q url.Values, key string, value int64) {
	q.Set(key, strconv.FormatInt(value, 10))
}

// SetUint64 sets an unsigned 64-bit integer parameter.
func SetUint64(q url.Values, key string, value uint64) {
	q.Set(key, strconv.FormatUint(value, 10))
}

// SetOptionalUint64 sets an unsigned integer parameter if provided.
func SetOptionalUint64(q url.Values, key string, value *uint64) {
	if value != nil {
		SetUint64(q, key, *value)
	}
}

// SetStrings sets a parameter with multiple values.
func SetStrings(q url.Values, key string, values []string) {
	if len(values) == 0 {
		return
	}

	q[key] = append([]string(nil), values...)
}

// SetFilters sets the JSON-encoded filters parameter.
func SetFilters(q url.Values, args filters.Args) error {
	value, err := args.Encode()
	if err != nil {
		return err
	}

	SetString(q, "filters", value)

	return nil
}
