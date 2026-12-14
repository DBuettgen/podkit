package common

import (
	"encoding/json"
	"fmt"
)

// StringSlice represents a string or an array of strings.
type StringSlice []string

// UnmarshalJSON decodes a string or an array of strings.
func (s *StringSlice) UnmarshalJSON(data []byte) error {
	var values []string

	if err := json.Unmarshal(data, &values); err == nil {
		*s = values
		return nil
	}

	var value string

	if err := json.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("invalid string slice: %w", err)
	}

	if value == "" {
		*s = nil
		return nil
	}

	*s = StringSlice{value}

	return nil
}
