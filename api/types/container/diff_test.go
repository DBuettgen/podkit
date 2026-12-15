package container

import (
	"encoding/json"
	"testing"
)

func TestChangeKindString(t *testing.T) {
	tests := []struct {
		kind ChangeKind
		want string
	}{
		{
			kind: ChangeModified,
			want: "modified",
		},
		{
			kind: ChangeAdded,
			want: "added",
		},
		{
			kind: ChangeDeleted,
			want: "deleted",
		},
		{
			kind: ChangeKind(99),
			want: "unknown(99)",
		},
		{
			kind: ChangeKind(-1),
			want: "unknown(-1)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.kind.String(); got != tt.want {
				t.Errorf(
					"String() = %q, want %q",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestChangeKindValues(t *testing.T) {
	if ChangeModified != 0 {
		t.Errorf("ChangeModified = %d, want 0", ChangeModified)
	}

	if ChangeAdded != 1 {
		t.Errorf("ChangeAdded = %d, want 1", ChangeAdded)
	}

	if ChangeDeleted != 2 {
		t.Errorf("ChangeDeleted = %d, want 2", ChangeDeleted)
	}
}

func TestChangeJSON(t *testing.T) {
	tests := []struct {
		name string
		body string
		want Change
	}{
		{
			name: "modified",
			body: `{"Path":"/etc/config","Kind":0}`,
			want: Change{
				Path: "/etc/config",
				Kind: ChangeModified,
			},
		},
		{
			name: "added",
			body: `{"Path":"/tmp/example","Kind":1}`,
			want: Change{
				Path: "/tmp/example",
				Kind: ChangeAdded,
			},
		},
		{
			name: "deleted",
			body: `{"Path":"/etc/example","Kind":2}`,
			want: Change{
				Path: "/etc/example",
				Kind: ChangeDeleted,
			},
		},
		{
			name: "unknown kind",
			body: `{"Path":"/example","Kind":99}`,
			want: Change{
				Path: "/example",
				Kind: ChangeKind(99),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Change

			if err := json.Unmarshal(
				[]byte(tt.body),
				&got,
			); err != nil {
				t.Fatal(err)
			}

			if got != tt.want {
				t.Errorf(
					"change = %+v, want %+v",
					got,
					tt.want,
				)
			}

			data, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}

			var roundTrip Change

			if err := json.Unmarshal(
				data,
				&roundTrip,
			); err != nil {
				t.Fatal(err)
			}

			if roundTrip != tt.want {
				t.Errorf(
					"round trip = %+v, want %+v",
					roundTrip,
					tt.want,
				)
			}
		})
	}
}
