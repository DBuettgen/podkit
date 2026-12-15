package image

import "github.com/dbuettgen/podkit/api/types/common"

// Summary contains metadata about a locally available image.
type Summary struct {
	ID             string            `json:"Id"`
	ParentID       string            `json:"ParentId"`
	RepoTags       []string          `json:"RepoTags"`
	RepoDigests    []string          `json:"RepoDigests"`
	Created        common.Timestamp  `json:"Created"`
	Size           int64             `json:"Size"`
	SharedSize     int64             `json:"SharedSize"`
	VirtualSize    int64             `json:"VirtualSize,omitempty"`
	Labels         map[string]string `json:"Labels"`
	Containers     int               `json:"Containers"`
	ReadOnly       bool              `json:"ReadOnly,omitempty"`
	Dangling       bool              `json:"Dangling,omitempty"`
	Arch           string            `json:"Arch,omitempty"`
	OS             string            `json:"Os,omitempty"`
	Digest         string            `json:"Digest,omitempty"`
	ConfigDigest   string            `json:"ConfigDigest,omitempty"`
	History        []string          `json:"History,omitempty"`
	Names          []string          `json:"Names,omitempty"`
	IsManifestList *bool             `json:"IsManifestList,omitempty"`
}
