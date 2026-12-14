package common

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"
)

// Timestamp represents a time encoded as RFC3339 or Unix seconds.
type Timestamp struct {
	time.Time
}

// UnmarshalJSON decodes an RFC3339 string or Unix timestamp.
func (t *Timestamp) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)

	if bytes.Equal(data, []byte("null")) {
		t.Time = time.Time{}
		return nil
	}

	var seconds int64
	if err := json.Unmarshal(data, &seconds); err == nil {
		t.Time = time.Unix(seconds, 0).UTC()
		return nil
	}

	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("invalid timestamp: %w", err)
	}

	if value == "" {
		t.Time = time.Time{}
		return nil
	}

	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return fmt.Errorf("invalid timestamp %q: %w", value, err)
	}

	t.Time = parsed

	return nil
}

// MarshalJSON encodes the timestamp as an RFC3339 string.
func (t Timestamp) MarshalJSON() ([]byte, error) {
	return t.Time.MarshalJSON()
}
