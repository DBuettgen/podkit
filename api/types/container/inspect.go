package container

import "github.com/dbuettgen/podkit/api/types/common"

// Inspect contains detailed container information.
type Inspect struct {
	ID              string           `json:"Id"`
	Name            string           `json:"Name"`
	Created         common.Timestamp `json:"Created"`
	Path            string           `json:"Path"`
	Args            []string         `json:"Args"`
	Image           string           `json:"Image"`
	ImageName       string           `json:"ImageName"`
	ImageDigest     string           `json:"ImageDigest"`
	Rootfs          string           `json:"Rootfs"`
	Pod             string           `json:"Pod"`
	Namespace       string           `json:"Namespace"`
	Driver          string           `json:"Driver"`
	OCIRuntime      string           `json:"OCIRuntime"`
	RestartCount    int32            `json:"RestartCount"`
	IsInfra         bool             `json:"IsInfra"`
	IsService       bool             `json:"IsService"`
	Dependencies    []string         `json:"Dependencies"`
	ExecIDs         []string         `json:"ExecIDs"`
	EffectiveCaps   []string         `json:"EffectiveCaps"`
	BoundingCaps    []string         `json:"BoundingCaps"`
	MountLabel      string           `json:"MountLabel"`
	ProcessLabel    string           `json:"ProcessLabel"`
	AppArmorProfile string           `json:"AppArmorProfile"`
	SizeRw          *int64           `json:"SizeRw"`
	SizeRootFs      int64            `json:"SizeRootFs"`
	State           *State           `json:"State"`
	Config          *Config          `json:"Config"`
	HostConfig      *HostConfig      `json:"HostConfig"`
	Mounts          []Mount          `json:"Mounts"`
	NetworkSettings *NetworkSettings `json:"NetworkSettings"`
}
