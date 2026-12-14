package container

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestCreateSpecMarshalJSON(t *testing.T) {
	memory := int64(256 * 1024 * 1024)
	quota := int64(100000)
	period := uint64(100000)
	privileged := false

	spec := CreateSpec{
		Name:       "web",
		Image:      "nginx:alpine",
		Privileged: &privileged,
		NetNS: &Namespace{
			Mode: "bridge",
		},
		Networks: map[string]NetworkOptions{
			"podman": {
				Aliases: []string{"web"},
			},
		},
		Volumes: []NamedVolume{
			{
				Name:    "web-data",
				Dest:    "/data",
				Options: []string{"rw"},
			},
		},
		ResourceLimits: &ResourceLimits{
			CPU: &CPUResources{
				Quota:  &quota,
				Period: &period,
			},
			Memory: &MemoryResources{
				Limit: &memory,
			},
		},
	}

	data, err := json.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}

	var got map[string]any

	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}

	const expected = `{
		"name": "web",
		"image": "nginx:alpine",
		"privileged": false,
		"netns": {
			"nsmode": "bridge"
		},
		"networks": {
			"podman": {
				"aliases": ["web"]
			}
		},
		"volumes": [
			{
				"name": "web-data",
				"dest": "/data",
				"options": ["rw"]
			}
		],
		"resource_limits": {
			"cpu": {
				"quota": 100000,
				"period": 100000
			},
			"memory": {
				"limit": 268435456
			}
		}
	}`

	var want map[string]any

	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("JSON = %s, want %s", data, expected)
	}
}
