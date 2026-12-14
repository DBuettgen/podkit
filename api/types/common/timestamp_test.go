package common

import (
	"encoding/json"
	"testing"
	"time"
)

func TestTimestampUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  time.Time
	}{
		{
			name:  "unix timestamp",
			input: `1700000000`,
			want:  time.Unix(1700000000, 0).UTC(),
		},
		{
			name:  "unix zero",
			input: `0`,
			want:  time.Unix(0, 0).UTC(),
		},
		{
			name:  "negative unix timestamp",
			input: `-1`,
			want:  time.Unix(-1, 0).UTC(),
		},
		{
			name:  "RFC3339",
			input: `"2025-01-01T12:00:00Z"`,
			want: time.Date(
				2025, 1, 1, 12, 0, 0, 0, time.UTC,
			),
		},
		{
			name:  "RFC3339Nano",
			input: `"2025-01-01T12:00:00.123456789Z"`,
			want: time.Date(
				2025, 1, 1, 12, 0, 0, 123456789, time.UTC,
			),
		},
		{
			name:  "timezone offset",
			input: `"2025-01-01T13:00:00+01:00"`,
			want: time.Date(
				2025, 1, 1, 12, 0, 0, 0, time.UTC,
			),
		},
		{
			name:  "null",
			input: `null`,
			want:  time.Time{},
		},
		{
			name:  "empty string",
			input: `""`,
			want:  time.Time{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Timestamp

			if err := json.Unmarshal([]byte(tt.input), &got); err != nil {
				t.Fatal(err)
			}

			if !got.Equal(tt.want) {
				t.Errorf("timestamp = %v, want %v", got.Time, tt.want)
			}
		})
	}
}

func TestTimestampUnmarshalInvalid(t *testing.T) {
	tests := []string{
		`"invalid"`,
		`"1700000000"`,
		`true`,
		`false`,
		`{}`,
		`[]`,
		`1.5`,
		`9223372036854775808`,
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			var timestamp Timestamp

			if err := json.Unmarshal([]byte(input), &timestamp); err == nil {
				t.Error("expected invalid timestamp error")
			}
		})
	}
}

func TestTimestampReset(t *testing.T) {
	for _, input := range []string{`null`, `""`} {
		t.Run(input, func(t *testing.T) {
			timestamp := Timestamp{
				Time: time.Now(),
			}

			if err := json.Unmarshal([]byte(input), &timestamp); err != nil {
				t.Fatal(err)
			}

			if !timestamp.IsZero() {
				t.Error("expected zero timestamp")
			}
		})
	}
}

func TestTimestampMarshalJSON(t *testing.T) {
	timestamp := Timestamp{
		Time: time.Date(
			2025, 1, 1, 12, 0, 0, 0, time.UTC,
		),
	}

	got, err := json.Marshal(timestamp)
	if err != nil {
		t.Fatal(err)
	}

	want := `"2025-01-01T12:00:00Z"`

	if string(got) != want {
		t.Errorf("JSON = %s, want %s", got, want)
	}
}

func TestTimestampMarshalZero(t *testing.T) {
	var timestamp Timestamp

	got, err := json.Marshal(timestamp)
	if err != nil {
		t.Fatal(err)
	}

	want := `"0001-01-01T00:00:00Z"`

	if string(got) != want {
		t.Errorf("JSON = %s, want %s", got, want)
	}
}
