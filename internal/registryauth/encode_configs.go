package registryauth

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/dbuettgen/podkit/api/types/registry"
)

// ConfigHeaderName is the registry authentication header used for image builds.
const ConfigHeaderName = "X-Registry-Config"

// EncodeConfigs encodes registry authentication configurations for image builds.
// An empty configuration map produces an empty header value.
func EncodeConfigs(configs registry.AuthConfigs) (string, error) {
	if len(configs) == 0 {
		return "", nil
	}

	data, err := json.Marshal(configs)
	if err != nil {
		return "", fmt.Errorf("encode registry authentication configs: %w", err)
	}

	return base64.URLEncoding.EncodeToString(data), nil
}
