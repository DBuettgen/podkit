package container

import (
	"encoding/json"
	"time"
)

// StatsOptions configures a container statistics request.
type StatsOptions struct {
	// Containers selects containers by name or ID.
	Containers []string

	// All includes non-running containers.
	All bool

	// Stream enables continuous statistics reporting.
	Stream bool

	// Interval is the reporting interval in seconds.
	// A zero value uses the server default.
	Interval int
}

// StatsReport contains statistics for one or more containers.
type StatsReport struct {
	Error json.RawMessage `json:"Error,omitempty"`
	Stats []Stats         `json:"Stats"`
}

// Stats contains resource usage statistics for a container.
type Stats struct {
	ContainerID string `json:"ContainerID"`
	Name        string `json:"Name"`

	CPU           float64  `json:"CPU"`
	AvgCPU        float64  `json:"AvgCPU"`
	CPUNano       uint64   `json:"CPUNano"`
	CPUSystemNano uint64   `json:"CPUSystemNano"`
	SystemNano    uint64   `json:"SystemNano"`
	PerCPU        []uint64 `json:"PerCPU,omitempty"`

	MemUsage uint64  `json:"MemUsage"`
	MemLimit uint64  `json:"MemLimit"`
	MemPerc  float64 `json:"MemPerc"`

	Network map[string]NetworkStats `json:"Network"`

	BlockInput  uint64 `json:"BlockInput"`
	BlockOutput uint64 `json:"BlockOutput"`

	PIDs uint64 `json:"PIDs"`

	UpTime   time.Duration `json:"UpTime"`
	Duration uint64        `json:"Duration"`
}

// NetworkStats contains statistics for a network interface.
type NetworkStats struct {
	RxBytes   uint64 `json:"RxBytes"`
	RxDropped uint64 `json:"RxDropped"`
	RxErrors  uint64 `json:"RxErrors"`
	RxPackets uint64 `json:"RxPackets"`

	TxBytes   uint64 `json:"TxBytes"`
	TxDropped uint64 `json:"TxDropped"`
	TxErrors  uint64 `json:"TxErrors"`
	TxPackets uint64 `json:"TxPackets"`
}
