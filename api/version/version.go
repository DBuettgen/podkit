package version

import (
	"fmt"
	"strconv"
	"strings"
)

// Version represents a numeric API version.
type Version struct {
	Major uint64
	Minor uint64
	Patch uint64
}

// Parse parses an API version with an optional v prefix.
func Parse(value string) (Version, error) {
	value = strings.TrimPrefix(strings.TrimSpace(value), "v")
	parts := strings.Split(value, ".")

	if len(parts) != 3 {
		return Version{}, fmt.Errorf("invalid API version %q", value)
	}

	var numbers [3]uint64

	for i, part := range parts {
		if part == "" {
			return Version{}, fmt.Errorf("invalid API version %q", value)
		}

		for _, ch := range part {
			if ch < '0' || ch > '9' {
				return Version{}, fmt.Errorf("invalid API version %q", value)
			}
		}

		number, err := strconv.ParseUint(part, 10, 64)
		if err != nil {
			return Version{}, fmt.Errorf("invalid API version %q: %w", value, err)
		}

		numbers[i] = number
	}

	return Version{
		Major: numbers[0],
		Minor: numbers[1],
		Patch: numbers[2],
	}, nil
}

// String returns the normalized API version without a v prefix.
func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

// Compare returns -1, 0, or 1 depending on the version ordering.
func (v Version) Compare(other Version) int {
	if v.Major != other.Major {
		return compare(v.Major, other.Major)
	}

	if v.Minor != other.Minor {
		return compare(v.Minor, other.Minor)
	}

	return compare(v.Patch, other.Patch)
}

func compare(a, b uint64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}
