package filters

import (
	"reflect"
	"testing"
)

func TestNew(t *testing.T) {
	f := New()

	if f == nil {
		t.Fatal("expected initialized filters")
	}

	if f.Len() != 0 {
		t.Errorf("Len() = %d, want 0", f.Len())
	}
}

func TestAdd(t *testing.T) {
	f := New()

	f.Add("status", "running")
	f.Add("status", "paused")
	f.Add("status", "running")

	want := []string{"running", "paused"}

	if got := f.Get("status"); !reflect.DeepEqual(got, want) {
		t.Errorf("Get() = %v, want %v", got, want)
	}
}

func TestGet(t *testing.T) {
	f := Args{
		"status": {"running"},
	}

	want := []string{"running"}

	if got := f.Get("status"); !reflect.DeepEqual(got, want) {
		t.Errorf("Get() = %v, want %v", got, want)
	}

	if got := f.Get("missing"); got != nil {
		t.Errorf("Get() = %v, want nil", got)
	}
}

func TestHas(t *testing.T) {
	f := Args{
		"status": {"running"},
	}

	if !f.Has("status") {
		t.Error("expected status filter")
	}

	if f.Has("missing") {
		t.Error("unexpected missing filter")
	}
}

func TestContains(t *testing.T) {
	f := Args{
		"status": {"running", "paused"},
	}

	if !f.Contains("status", "running") {
		t.Error("expected running value")
	}

	if f.Contains("status", "exited") {
		t.Error("unexpected exited value")
	}

	if f.Contains("missing", "running") {
		t.Error("unexpected value for missing filter")
	}
}

func TestRemove(t *testing.T) {
	f := Args{
		"status": {"running", "paused", "exited"},
	}

	f.Remove("status", "paused")

	want := []string{"running", "exited"}

	if got := f.Get("status"); !reflect.DeepEqual(got, want) {
		t.Errorf("Get() = %v, want %v", got, want)
	}

	f.Remove("status", "running")
	f.Remove("status", "exited")

	if f.Has("status") {
		t.Error("expected empty filter to be removed")
	}
}

func TestRemoveDuplicates(t *testing.T) {
	f := Args{
		"status": {"running", "paused", "running"},
	}

	f.Remove("status", "running")

	want := []string{"paused"}

	if got := f.Get("status"); !reflect.DeepEqual(got, want) {
		t.Errorf("Get() = %v, want %v", got, want)
	}
}

func TestRemoveMissing(t *testing.T) {
	f := Args{
		"status": {"running"},
	}

	f.Remove("status", "paused")
	f.Remove("missing", "value")

	if !f.Contains("status", "running") {
		t.Error("existing filter was modified")
	}

	if f.Len() != 1 {
		t.Errorf("Len() = %d, want 1", f.Len())
	}
}

func TestDelete(t *testing.T) {
	f := Args{
		"status": {"running"},
		"label":  {"app=nginx"},
	}

	f.Delete("status")

	if f.Has("status") {
		t.Error("expected status filter to be deleted")
	}

	if !f.Has("label") {
		t.Error("expected label filter to remain")
	}
}

func TestLen(t *testing.T) {
	f := Args{
		"status": {"running", "paused"},
		"label":  {"app=nginx"},
	}

	if got := f.Len(); got != 2 {
		t.Errorf("Len() = %d, want 2", got)
	}
}

func TestClone(t *testing.T) {
	original := Args{
		"status": {"running", "paused"},
		"label":  {"app=nginx"},
	}

	cloned := original.Clone()

	if !reflect.DeepEqual(original, cloned) {
		t.Errorf("Clone() = %v, want %v", cloned, original)
	}

	cloned["status"][0] = "exited"
	cloned.Delete("label")
	cloned.Add("name", "web")

	if !original.Contains("status", "running") {
		t.Error("original filter values were modified")
	}

	if !original.Has("label") {
		t.Error("original label filter was removed")
	}

	if original.Has("name") {
		t.Error("original filters contain cloned key")
	}
}

func TestEncode(t *testing.T) {
	f := Args{
		"status": {"running", "paused"},
		"label":  {"app=nginx"},
	}

	got, err := f.Encode()
	if err != nil {
		t.Fatal(err)
	}

	want := `{"label":["app=nginx"],"status":["running","paused"]}`

	if got != want {
		t.Errorf("Encode() = %q, want %q", got, want)
	}
}

func TestEncodeEmpty(t *testing.T) {
	tests := []struct {
		name    string
		filters Args
	}{
		{
			name:    "empty",
			filters: New(),
		},
		{
			name:    "nil",
			filters: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.filters.Encode()
			if err != nil {
				t.Fatal(err)
			}

			if got != "" {
				t.Errorf("Encode() = %q, want empty string", got)
			}
		})
	}
}
