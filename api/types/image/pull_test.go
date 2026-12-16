package image

import (
	"testing"
	"time"

	"github.com/dbuettgen/podkit/api/types/registry"
)

func TestPullPolicyValues(t *testing.T) {
	tests := []struct {
		name   string
		policy PullPolicy
		want   string
	}{
		{
			name:   "always",
			policy: PullPolicyAlways,
			want:   "always",
		},
		{
			name:   "missing",
			policy: PullPolicyMissing,
			want:   "missing",
		},
		{
			name:   "never",
			policy: PullPolicyNever,
			want:   "never",
		},
		{
			name:   "newer",
			policy: PullPolicyNewer,
			want:   "newer",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(tt.policy); got != tt.want {
				t.Errorf(
					"policy = %q, want %q",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestPullOptionsZeroValue(t *testing.T) {
	var opts PullOptions

	if opts.Auth != nil {
		t.Error("expected nil authentication")
	}

	if opts.Policy != "" {
		t.Error("expected empty pull policy")
	}

	if opts.Architecture != "" {
		t.Error("expected empty architecture")
	}

	if opts.OS != "" {
		t.Error("expected empty operating system")
	}

	if opts.Variant != "" {
		t.Error("expected empty variant")
	}

	if opts.AllTags {
		t.Error("expected AllTags to be false")
	}

	if opts.TLSVerify != nil {
		t.Error("expected nil TLS verification")
	}

	if opts.Retry != nil {
		t.Error("expected nil retry count")
	}

	if opts.RetryDelay != 0 {
		t.Error("expected zero retry delay")
	}
}

func TestPullOptionsExplicitValues(t *testing.T) {
	tlsVerify := true
	retry := uint64(5)

	opts := PullOptions{
		Auth: &registry.AuthConfig{
			Username:      "deployment",
			Password:      "example-token",
			ServerAddress: "registry.example.com",
		},
		Policy:       PullPolicyMissing,
		Architecture: "arm64",
		OS:           "linux",
		Variant:      "v8",
		AllTags:      true,
		TLSVerify:    &tlsVerify,
		Retry:        &retry,
		RetryDelay:   5 * time.Second,
	}

	if opts.Auth == nil {
		t.Fatal("expected registry authentication")
	}

	if opts.Auth.Username != "deployment" {
		t.Error("unexpected registry username")
	}

	if opts.Policy != PullPolicyMissing {
		t.Error("unexpected pull policy")
	}

	if opts.Architecture != "arm64" {
		t.Error("unexpected architecture")
	}

	if opts.OS != "linux" {
		t.Error("unexpected operating system")
	}

	if opts.Variant != "v8" {
		t.Error("unexpected variant")
	}

	if !opts.AllTags {
		t.Error("expected AllTags to be true")
	}

	if opts.TLSVerify == nil || !*opts.TLSVerify {
		t.Error("expected TLS verification")
	}

	if opts.Retry == nil || *opts.Retry != 5 {
		t.Error("unexpected retry count")
	}

	if opts.RetryDelay != 5*time.Second {
		t.Error("unexpected retry delay")
	}
}

func TestPullOptionsExplicitZeroValues(t *testing.T) {
	tlsVerify := false
	retry := uint64(0)

	opts := PullOptions{
		TLSVerify: &tlsVerify,
		Retry:     &retry,
	}

	if opts.TLSVerify == nil {
		t.Fatal("expected explicit TLS verification value")
	}

	if *opts.TLSVerify {
		t.Error("expected TLS verification to be disabled")
	}

	if opts.Retry == nil {
		t.Fatal("expected explicit retry count")
	}

	if *opts.Retry != 0 {
		t.Error("expected zero retries")
	}
}
