package container

import "time"

// WaitCondition identifies a container state to wait for.
type WaitCondition string

const (
	WaitConditionConfigured WaitCondition = "configured"
	WaitConditionCreated    WaitCondition = "created"
	WaitConditionRunning    WaitCondition = "running"
	WaitConditionStopped    WaitCondition = "stopped"
	WaitConditionPaused     WaitCondition = "paused"
	WaitConditionExited     WaitCondition = "exited"
	WaitConditionRemoving   WaitCondition = "removing"
	WaitConditionStopping   WaitCondition = "stopping"
	WaitConditionHealthy    WaitCondition = "healthy"
	WaitConditionUnhealthy  WaitCondition = "unhealthy"
)

// WaitOptions configures a container wait request.
type WaitOptions struct {
	// Conditions specifies the states that release the wait.
	// An empty slice uses the server default.
	Conditions []WaitCondition

	// Interval is the server-side polling interval.
	// A zero value uses the server default.
	Interval time.Duration
}
