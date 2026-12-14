package container

import "github.com/dbuettgen/podkit/api/types/common"

// State describes the current container state.
type State struct {
	Status        string           `json:"Status"`
	OCIVersion    string           `json:"OciVersion"`
	Running       bool             `json:"Running"`
	Paused        bool             `json:"Paused"`
	Restarting    bool             `json:"Restarting"`
	OOMKilled     bool             `json:"OOMKilled"`
	Dead          bool             `json:"Dead"`
	PID           int              `json:"Pid"`
	ConmonPID     int              `json:"ConmonPid"`
	ExitCode      int32            `json:"ExitCode"`
	Error         string           `json:"Error"`
	StartedAt     common.Timestamp `json:"StartedAt"`
	FinishedAt    common.Timestamp `json:"FinishedAt"`
	CgroupPath    string           `json:"CgroupPath"`
	Checkpointed  bool             `json:"Checkpointed"`
	Restored      bool             `json:"Restored"`
	StoppedByUser bool             `json:"StoppedByUser"`
	Health        *Health          `json:"Health"`
}

// Health describes the current health check status.
type Health struct {
	Status        string      `json:"Status"`
	FailingStreak int         `json:"FailingStreak"`
	Log           []HealthLog `json:"Log"`
}

// HealthLog represents a health check execution.
type HealthLog struct {
	Start    common.Timestamp `json:"Start"`
	End      common.Timestamp `json:"End"`
	ExitCode int              `json:"ExitCode"`
	Output   string           `json:"Output"`
}
