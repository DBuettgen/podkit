package registryauth

import (
	"encoding/base64"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/dbuettgen/podkit/api/types/registry"
)

func TestHeaderName(t *testing.T) {
	if HeaderName != "X-Registry-Auth" {
		t.Errorf("unexpected header name: %q", HeaderName)
	}
}

func TestEncodeNil(t *testing.T) {
	encoded, err := Encode(nil)
	if err != nil {
		t.Fatal(err)
	}

	if encoded != "" {
		t.Error("expected empty authentication header")
	}
}

func TestEncodeEmpty(t *testing.T) {
	encoded, err := Encode(&registry.AuthConfig{})
	if err != nil {
		t.Fatal(err)
	}

	if encoded != "e30=" {
		t.Error("unexpected empty authentication payload")
	}
}

func TestEncode(t *testing.T) {
	tests := []struct {
		name string
		auth registry.AuthConfig
		want map[string]string
	}{
		{
			name: "username and password",
			auth: registry.AuthConfig{
				Username:      "deployment",
				Password:      "example-password",
				ServerAddress: "registry.example.com",
			},
			want: map[string]string{
				"username":      "deployment",
				"password":      "example-password",
				"serveraddress": "registry.example.com",
			},
		},
		{
			name: "personal access token",
			auth: registry.AuthConfig{
				Username:      "developer",
				Password:      "example-token",
				ServerAddress: "ghcr.io",
			},
			want: map[string]string{
				"username":      "developer",
				"password":      "example-token",
				"serveraddress": "ghcr.io",
			},
		},
		{
			name: "preencoded credentials",
			auth: registry.AuthConfig{
				Auth: "dXNlcjpwYXNz",
			},
			want: map[string]string{
				"auth": "dXNlcjpwYXNz",
			},
		},
		{
			name: "identity token",
			auth: registry.AuthConfig{
				IdentityToken: "example-identity-token",
				ServerAddress: "registry.example.com",
			},
			want: map[string]string{
				"identitytoken": "example-identity-token",
				"serveraddress": "registry.example.com",
			},
		},
		{
			name: "registry token",
			auth: registry.AuthConfig{
				RegistryToken: "example-registry-token",
			},
			want: map[string]string{
				"registrytoken": "example-registry-token",
			},
		},
		{
			name: "registry with port",
			auth: registry.AuthConfig{
				Username:      "user",
				Password:      "password",
				ServerAddress: "localhost:5000",
			},
			want: map[string]string{
				"username":      "user",
				"password":      "password",
				"serveraddress": "localhost:5000",
			},
		},
		{
			name: "special characters",
			auth: registry.AuthConfig{
				Username: "user@example.com",
				Password: "p@ss:w/rd+=\"\\",
			},
			want: map[string]string{
				"username": "user@example.com",
				"password": "p@ss:w/rd+=\"\\",
			},
		},
		{
			name: "unicode credentials",
			auth: registry.AuthConfig{
				Username: "benutzer",
				Password: "pässwörd-秘密",
			},
			want: map[string]string{
				"username": "benutzer",
				"password": "pässwörd-秘密",
			},
		},
		{
			name: "all fields",
			auth: registry.AuthConfig{
				Username:      "user",
				Password:      "password",
				Auth:          "encoded-auth",
				ServerAddress: "registry.example.com",
				IdentityToken: "identity-token",
				RegistryToken: "registry-token",
			},
			want: map[string]string{
				"username":      "user",
				"password":      "password",
				"auth":          "encoded-auth",
				"serveraddress": "registry.example.com",
				"identitytoken": "identity-token",
				"registrytoken": "registry-token",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := Encode(&tt.auth)
			if err != nil {
				t.Fatal(err)
			}

			data, err := base64.URLEncoding.DecodeString(encoded)
			if err != nil {
				t.Fatal("invalid URL-safe base64 payload")
			}

			var got map[string]string

			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal("invalid authentication JSON")
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Error("unexpected authentication payload")
			}
		})
	}
}

func TestEncodeRoundTrip(t *testing.T) {
	want := registry.AuthConfig{
		Username:      "deployment",
		Password:      "example-token",
		ServerAddress: "registry.example.com",
	}

	encoded, err := Encode(&want)
	if err != nil {
		t.Fatal(err)
	}

	data, err := base64.URLEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}

	var got registry.AuthConfig

	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Error("authentication round trip mismatch")
	}
}

func TestEncodeDoesNotModifyConfig(t *testing.T) {
	auth := registry.AuthConfig{
		Username:      "deployment",
		Password:      "example-password",
		ServerAddress: "registry.example.com",
	}

	original := auth

	if _, err := Encode(&auth); err != nil {
		t.Fatal(err)
	}

	if auth != original {
		t.Error("authentication configuration was modified")
	}
}

func TestEncodeDeterministic(t *testing.T) {
	auth := &registry.AuthConfig{
		Username: "user",
		Password: "password",
	}

	first, err := Encode(auth)
	if err != nil {
		t.Fatal(err)
	}

	second, err := Encode(auth)
	if err != nil {
		t.Fatal(err)
	}

	if first != second {
		t.Error("authentication encoding is not deterministic")
	}
}
