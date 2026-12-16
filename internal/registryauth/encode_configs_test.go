package registryauth

import (
	"encoding/base64"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/dbuettgen/podkit/api/types/registry"
)

func TestEncodeConfigsEmpty(t *testing.T) {
	tests := []struct {
		name    string
		configs registry.AuthConfigs
	}{
		{
			name: "nil",
		},
		{
			name:    "empty map",
			configs: registry.AuthConfigs{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := EncodeConfigs(tt.configs)
			if err != nil {
				t.Fatalf("encode configs: %v", err)
			}

			if got != "" {
				t.Fatal("expected empty header value")
			}
		})
	}
}

func TestEncodeConfigsRoundTrip(t *testing.T) {
	tests := []struct {
		name    string
		configs registry.AuthConfigs
	}{
		{
			name: "single registry",
			configs: registry.AuthConfigs{
				"ghcr.io": {
					Username: "podkit",
					Password: "test-token",
				},
			},
		},
		{
			name: "multiple registries",
			configs: registry.AuthConfigs{
				"ghcr.io": {
					Username: "podkit",
					Password: "test-token",
				},
				"127.0.0.1:5000": {
					Username: "local-user",
					Password: "local-password",
				},
			},
		},
		{
			name: "identity token",
			configs: registry.AuthConfigs{
				"registry.example.com": {
					IdentityToken: "identity-token",
				},
			},
		},
		{
			name: "registry token",
			configs: registry.AuthConfigs{
				"registry.example.com": {
					RegistryToken: "registry-token",
				},
			},
		},
		{
			name: "special characters",
			configs: registry.AuthConfigs{
				"registry.example.com": {
					Username: "podkit@example.com",
					Password: "p@ss:\"word/ä+?",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := EncodeConfigs(tt.configs)
			if err != nil {
				t.Fatalf("encode configs: %v", err)
			}

			if encoded == "" {
				t.Fatal("expected encoded configs")
			}

			data, err := base64.URLEncoding.DecodeString(encoded)
			if err != nil {
				t.Fatalf("decode base64: %v", err)
			}

			var decoded registry.AuthConfigs

			if err := json.Unmarshal(data, &decoded); err != nil {
				t.Fatalf("decode configs: %v", err)
			}

			if !reflect.DeepEqual(decoded, tt.configs) {
				t.Fatal("authentication configs changed during encoding")
			}
		})
	}
}

func TestConfigHeaderName(t *testing.T) {
	if ConfigHeaderName != "X-Registry-Config" {
		t.Fatalf("unexpected header name: %q", ConfigHeaderName)
	}
}
