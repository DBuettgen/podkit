package query

import (
	"net/url"
	"reflect"
	"testing"

	"github.com/dbuettgen/podkit/api/types/filters"
)

func TestSetString(t *testing.T) {
	q := url.Values{}

	SetString(q, "name", "nginx")
	SetString(q, "empty", "")

	if got := q.Get("name"); got != "nginx" {
		t.Errorf("name = %q, want nginx", got)
	}

	if q.Has("empty") {
		t.Error("unexpected empty parameter")
	}
}

func TestSetBool(t *testing.T) {
	q := url.Values{}

	SetBool(q, "all", true)
	SetBool(q, "force", false)

	if got := q.Get("all"); got != "true" {
		t.Errorf("all = %q, want true", got)
	}

	if got := q.Get("force"); got != "false" {
		t.Errorf("force = %q, want false", got)
	}
}

func TestSetOptionalBool(t *testing.T) {
	q := url.Values{}

	enabled := true
	disabled := false

	SetOptionalBool(q, "enabled", &enabled)
	SetOptionalBool(q, "disabled", &disabled)
	SetOptionalBool(q, "missing", nil)

	if got := q.Get("enabled"); got != "true" {
		t.Errorf("enabled = %q, want true", got)
	}

	if got := q.Get("disabled"); got != "false" {
		t.Errorf("disabled = %q, want false", got)
	}

	if q.Has("missing") {
		t.Error("unexpected missing parameter")
	}
}

func TestSetInt(t *testing.T) {
	q := url.Values{}

	SetInt(q, "limit", 10)
	SetInt(q, "zero", 0)
	SetInt(q, "negative", -1)

	want := url.Values{
		"limit":    {"10"},
		"zero":     {"0"},
		"negative": {"-1"},
	}

	if !reflect.DeepEqual(q, want) {
		t.Errorf("query = %v, want %v", q, want)
	}
}

func TestSetOptionalInt(t *testing.T) {
	q := url.Values{}

	timeout := 10
	zero := 0

	SetOptionalInt(q, "timeout", &timeout)
	SetOptionalInt(q, "zero", &zero)
	SetOptionalInt(q, "missing", nil)

	want := url.Values{
		"timeout": {"10"},
		"zero":    {"0"},
	}

	if !reflect.DeepEqual(q, want) {
		t.Errorf("query = %v, want %v", q, want)
	}
}

func TestSetInt64(t *testing.T) {
	q := url.Values{}

	SetInt64(q, "size", 4294967296)
	SetInt64(q, "swap", -1)

	want := url.Values{
		"size": {"4294967296"},
		"swap": {"-1"},
	}

	if !reflect.DeepEqual(q, want) {
		t.Errorf("query = %v, want %v", q, want)
	}
}

func TestSetUint64(t *testing.T) {
	q := url.Values{}

	SetUint64(q, "size", 4294967296)
	SetUint64(q, "zero", 0)

	want := url.Values{
		"size": {"4294967296"},
		"zero": {"0"},
	}

	if !reflect.DeepEqual(q, want) {
		t.Errorf("query = %v, want %v", q, want)
	}
}

func TestSetOptionalUint64(t *testing.T) {
	q := url.Values{}

	value := uint64(100)
	zero := uint64(0)

	SetOptionalUint64(q, "value", &value)
	SetOptionalUint64(q, "zero", &zero)
	SetOptionalUint64(q, "missing", nil)

	want := url.Values{
		"value": {"100"},
		"zero":  {"0"},
	}

	if !reflect.DeepEqual(q, want) {
		t.Errorf("query = %v, want %v", q, want)
	}
}

func TestSetStrings(t *testing.T) {
	q := url.Values{}

	values := []string{"nginx", "redis"}

	SetStrings(q, "names", values)
	SetStrings(q, "empty", []string{})
	SetStrings(q, "nil", nil)

	want := url.Values{
		"names": {"nginx", "redis"},
	}

	if !reflect.DeepEqual(q, want) {
		t.Errorf("query = %v, want %v", q, want)
	}

	values[0] = "changed"

	if got := q["names"][0]; got != "nginx" {
		t.Errorf("names[0] = %q, want nginx", got)
	}
}

func TestSetFilters(t *testing.T) {
	q := url.Values{}

	f := filters.Args{
		"status": {"running"},
		"label":  {"app=nginx"},
	}

	if err := SetFilters(q, f); err != nil {
		t.Fatal(err)
	}

	want := `{"label":["app=nginx"],"status":["running"]}`

	if got := q.Get("filters"); got != want {
		t.Errorf("filters = %q, want %q", got, want)
	}
}

func TestSetFiltersEmpty(t *testing.T) {
	tests := []struct {
		name    string
		filters filters.Args
	}{
		{
			name:    "empty",
			filters: filters.New(),
		},
		{
			name:    "nil",
			filters: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := url.Values{}

			if err := SetFilters(q, tt.filters); err != nil {
				t.Fatal(err)
			}

			if q.Has("filters") {
				t.Error("unexpected filters parameter")
			}
		})
	}
}

func TestQueryEncoding(t *testing.T) {
	q := url.Values{}

	SetBool(q, "all", true)
	SetString(q, "name", "my container")

	if err := SetFilters(q, filters.Args{
		"status": {"running"},
	}); err != nil {
		t.Fatal(err)
	}

	want := "all=true&filters=%7B%22status%22%3A%5B%22running%22%5D%7D&name=my+container"

	if got := q.Encode(); got != want {
		t.Errorf("Encode() = %q, want %q", got, want)
	}
}
