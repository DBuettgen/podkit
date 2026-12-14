package common

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestStringSliceUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  StringSlice
	}{
		{
			name:  "single string",
			input: `"/bin/sh"`,
			want:  StringSlice{"/bin/sh"},
		},
		{
			name:  "string with spaces",
			input: `"/bin/sh -c"`,
			want:  StringSlice{"/bin/sh -c"},
		},
		{
			name:  "array",
			input: `["/bin/sh","-c"]`,
			want:  StringSlice{"/bin/sh", "-c"},
		},
		{
			name:  "single element array",
			input: `["nginx"]`,
			want:  StringSlice{"nginx"},
		},
		{
			name:  "empty array",
			input: `[]`,
			want:  StringSlice{},
		},
		{
			name:  "empty string",
			input: `""`,
			want:  nil,
		},
		{
			name:  "null",
			input: `null`,
			want:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got StringSlice

			if err := json.Unmarshal([]byte(tt.input), &got); err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("StringSlice = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestStringSliceUnmarshalInvalid(t *testing.T) {
	tests := []string{
		`123`,
		`true`,
		`false`,
		`{}`,
		`[1,2,3]`,
		`["valid",123]`,
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			var values StringSlice

			if err := json.Unmarshal([]byte(input), &values); err == nil {
				t.Error("expected invalid string slice error")
			}
		})
	}
}

func TestStringSliceReset(t *testing.T) {
	for _, input := range []string{`null`, `""`} {
		t.Run(input, func(t *testing.T) {
			values := StringSlice{"existing"}

			if err := json.Unmarshal([]byte(input), &values); err != nil {
				t.Fatal(err)
			}

			if values != nil {
				t.Errorf("StringSlice = %#v, want nil", values)
			}
		})
	}
}

func TestStringSliceMarshalJSON(t *testing.T) {
	tests := []struct {
		name  string
		value StringSlice
		want  string
	}{
		{
			name:  "multiple values",
			value: StringSlice{"/bin/sh", "-c"},
			want:  `["/bin/sh","-c"]`,
		},
		{
			name:  "single value",
			value: StringSlice{"nginx"},
			want:  `["nginx"]`,
		},
		{
			name:  "empty",
			value: StringSlice{},
			want:  `[]`,
		},
		{
			name:  "nil",
			value: nil,
			want:  `null`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.value)
			if err != nil {
				t.Fatal(err)
			}

			if string(got) != tt.want {
				t.Errorf("JSON = %s, want %s", got, tt.want)
			}
		})
	}
}
