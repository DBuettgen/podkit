package image

import "github.com/dbuettgen/podkit/api/types/common"

// Inspect contains detailed metadata about a locally available image.
type Inspect struct {
	ID           string            `json:"Id"`
	Digest       string            `json:"Digest"`
	RepoTags     []string          `json:"RepoTags"`
	RepoDigests  []string          `json:"RepoDigests"`
	Parent       string            `json:"Parent"`
	Comment      string            `json:"Comment"`
	Created      common.Timestamp  `json:"Created"`
	Config       *Config           `json:"Config"`
	Version      string            `json:"Version"`
	Author       string            `json:"Author"`
	Architecture string            `json:"Architecture"`
	OS           string            `json:"Os"`
	Size         int64             `json:"Size"`
	VirtualSize  int64             `json:"VirtualSize"`
	GraphDriver  *GraphDriver      `json:"GraphDriver"`
	RootFS       *RootFS           `json:"RootFS"`
	Labels       map[string]string `json:"Labels"`
	Annotations  map[string]string `json:"Annotations"`
	ManifestType string            `json:"ManifestType"`
	User         string            `json:"User"`
	History      []History         `json:"History"`
	NamesHistory []string          `json:"NamesHistory"`
	HealthCheck  *HealthConfig     `json:"Healthcheck,omitempty"`
}

// GraphDriver describes the storage driver used by an image.
type GraphDriver struct {
	Name string            `json:"Name"`
	Data map[string]string `json:"Data"`
}

// History describes an entry in the image build history.
type History struct {
	Created    common.Timestamp `json:"created,omitempty"`
	CreatedBy  string           `json:"created_by,omitempty"`
	Author     string           `json:"author,omitempty"`
	Comment    string           `json:"comment,omitempty"`
	EmptyLayer bool             `json:"empty_layer,omitempty"`
}
