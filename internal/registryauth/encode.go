package registryauth

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/dbuettgen/podkit/api/types/registry"
)

// HeaderName is the HTTP header used to transmit registry credentials.
const HeaderName = "X-Registry-Auth"

// Encode returns a URL-safe base64-encoded registry authentication payload.
// A nil configuration produces an empty header value.
func Encode(auth *registry.AuthConfig) (string, error) {
	if auth == nil {
		return "", nil
	}

	data, err := json.Marshal(auth)
	if err != nil {
		return "", fmt.Errorf("encode registry authentication: %w", err)
	}

	return base64.URLEncoding.EncodeToString(data), nil
}
