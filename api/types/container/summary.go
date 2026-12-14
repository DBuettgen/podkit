package container

import "github.com/dbuettgen/podkit/api/types/common"

// Summary represents a container returned by a list request.
type Summary struct {
	ID           string              `json:"Id"`
	Names        []string            `json:"Names"`
	Image        string              `json:"Image"`
	ImageID      string              `json:"ImageID"`
	Command      []string            `json:"Command"`
	Created      common.Timestamp    `json:"Created"`
	CreatedAt    string              `json:"CreatedAt"`
	State        string              `json:"State"`
	Status       string              `json:"Status"`
	Labels       map[string]string   `json:"Labels"`
	Networks     []string            `json:"Networks"`
	Ports        []PortMapping       `json:"Ports"`
	ExposedPorts map[uint16][]string `json:"ExposedPorts"`
	Mounts       []string            `json:"Mounts"`
	Pod          string              `json:"Pod"`
	PodName      string              `json:"PodName"`
	IsInfra      bool                `json:"IsInfra"`
	AutoRemove   bool                `json:"AutoRemove"`
	Exited       bool                `json:"Exited"`
	ExitCode     int32               `json:"ExitCode"`
	ExitedAt     int64               `json:"ExitedAt"`
	StartedAt    int64               `json:"StartedAt"`
	PID          int                 `json:"Pid"`
	Restarts     uint                `json:"Restarts"`
	CIDFile      string              `json:"CIDFile"`
	Size         *Size               `json:"Size"`
}

// PortMapping describes a container port mapping.
type PortMapping struct {
	HostIP        string `json:"host_ip,omitempty"`
	HostPort      uint16 `json:"host_port,omitempty"`
	ContainerPort uint16 `json:"container_port"`
	Protocol      string `json:"protocol,omitempty"`
	Range         uint16 `json:"range,omitempty"`
}

// Size describes container filesystem usage in bytes.
type Size struct {
	RootFsSize int64 `json:"rootFsSize"`
	RwSize     int64 `json:"rwSize"`
}
