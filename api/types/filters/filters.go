package filters

import "encoding/json"

// Args represents a collection of API filters.
type Args map[string][]string

// New creates an empty filter collection.
func New() Args {
	return make(Args)
}

// Add adds a value to the specified filter.
func (a Args) Add(key, value string) {
	if a.Contains(key, value) {
		return
	}

	a[key] = append(a[key], value)
}

// Get returns the values associated with a filter.
func (a Args) Get(key string) []string {
	return a[key]
}

// Has reports whether a filter exists.
func (a Args) Has(key string) bool {
	_, ok := a[key]
	return ok
}

// Contains reports whether a filter contains the given value.
func (a Args) Contains(key, value string) bool {
	for _, v := range a[key] {
		if v == value {
			return true
		}
	}

	return false
}

// Remove removes a value from the specified filter.
func (a Args) Remove(key, value string) {
	values := a[key]

	for i := 0; i < len(values); {
		if values[i] != value {
			i++
			continue
		}

		values = append(values[:i], values[i+1:]...)
	}

	if len(values) == 0 {
		delete(a, key)
		return
	}

	a[key] = values
}

// Delete removes a filter and all its values.
func (a Args) Delete(key string) {
	delete(a, key)
}

// Len returns the number of filter keys.
func (a Args) Len() int {
	return len(a)
}

// Clone returns an independent copy of the filters.
func (a Args) Clone() Args {
	result := New()

	for key, values := range a {
		result[key] = append([]string(nil), values...)
	}

	return result
}

// Encode returns the JSON representation of the filters.
// Empty filters are encoded as an empty string.
func (a Args) Encode() (string, error) {
	if len(a) == 0 {
		return "", nil
	}

	data, err := json.Marshal(a)
	if err != nil {
		return "", err
	}

	return string(data), nil
}
