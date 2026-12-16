package image

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestRemoveOptionsZeroValue(t *testing.T) {
	var opts RemoveOptions

	if opts.Force != nil {
		t.Error("expected nil force")
	}

	if opts.Ignore != nil {
		t.Error("expected nil ignore")
	}

	if opts.LookupManifest != nil {
		t.Error("expected nil lookup manifest")
	}
}

func TestRemoveOptionsExplicitValues(t *testing.T) {
	for _, value := range []bool{false, true} {
		opts := RemoveOptions{
			Force:          &value,
			Ignore:         &value,
			LookupManifest: &value,
		}

		if opts.Force == nil || *opts.Force != value {
			t.Errorf("unexpected force value for %t", value)
		}

		if opts.Ignore == nil || *opts.Ignore != value {
			t.Errorf("unexpected ignore value for %t", value)
		}

		if opts.LookupManifest == nil || *opts.LookupManifest != value {
			t.Errorf("unexpected lookup manifest value for %t", value)
		}
	}
}

func TestRemoveReportJSON(t *testing.T) {
	tests := []struct {
		name string
		body string
		want RemoveReport
	}{
		{
			name: "complete report",
			body: `{
				"Deleted":["abc123","def456"],
				"Untagged":["localhost/app:latest"],
				"ExitCode":0,
				"Errors":[]
			}`,
			want: RemoveReport{
				Deleted:  []string{"abc123", "def456"},
				Untagged: []string{"localhost/app:latest"},
				Errors:   []string{},
			},
		},
		{
			name: "untagged only",
			body: `{
				"Untagged":["localhost/app:latest"],
				"ExitCode":0,
				"Errors":[]
			}`,
			want: RemoveReport{
				Untagged: []string{"localhost/app:latest"},
				Errors:   []string{},
			},
		},
		{
			name: "ignored missing image",
			body: `{"ExitCode":0,"Errors":[]}`,
			want: RemoveReport{
				Errors: []string{},
			},
		},
		{
			name: "null slices",
			body: `{
				"Deleted":null,
				"Untagged":null,
				"ExitCode":0,
				"Errors":null
			}`,
			want: RemoveReport{},
		},
		{
			name: "empty slices",
			body: `{
				"Deleted":[],
				"Untagged":[],
				"ExitCode":0,
				"Errors":[]
			}`,
			want: RemoveReport{
				Deleted:  []string{},
				Untagged: []string{},
				Errors:   []string{},
			},
		},
		{
			name: "missing fields",
			body: `{}`,
			want: RemoveReport{},
		},
		{
			name: "reported errors",
			body: `{
				"Deleted":["abc123"],
				"ExitCode":2,
				"Errors":["image removal failed"]
			}`,
			want: RemoveReport{
				Deleted:  []string{"abc123"},
				ExitCode: 2,
				Errors:   []string{"image removal failed"},
			},
		},
		{
			name: "unknown fields",
			body: `{"ExitCode":0,"FutureField":true}`,
			want: RemoveReport{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var report RemoveReport

			if err := json.Unmarshal([]byte(tt.body), &report); err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(report, tt.want) {
				t.Errorf("report = %#v, want %#v", report, tt.want)
			}
		})
	}
}

func TestRemoveReportJSONFieldNames(t *testing.T) {
	report := RemoveReport{
		Deleted:  []string{"abc123"},
		Untagged: []string{"localhost/app:latest"},
		ExitCode: 0,
		Errors:   []string{},
	}

	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}

	var fields map[string]json.RawMessage

	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}

	if len(fields) != 4 {
		t.Errorf("field count = %d, want 4", len(fields))
	}

	for _, name := range []string{
		"Deleted",
		"Untagged",
		"ExitCode",
		"Errors",
	} {
		if _, ok := fields[name]; !ok {
			t.Errorf("missing JSON field %q", name)
		}
	}
}
