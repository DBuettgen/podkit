package container

// HealthStatus represents the outcome of a container health check.
type HealthStatus string

const (
	// HealthStatusStarting indicates that the container is starting.
	HealthStatusStarting HealthStatus = "starting"

	// HealthStatusHealthy indicates a successful health check.
	HealthStatusHealthy HealthStatus = "healthy"

	// HealthStatusUnhealthy indicates a failed health check.
	HealthStatusUnhealthy HealthStatus = "unhealthy"
)

// HealthCheckResult contains the result of a health check execution.
type HealthCheckResult struct {
	Status        HealthStatus `json:"Status"`
	FailingStreak int          `json:"FailingStreak"`
	Log           []HealthLog  `json:"Log"`
}

// IsHealthy reports whether the health check succeeded.
func (r HealthCheckResult) IsHealthy() bool {
	return r.Status == HealthStatusHealthy
}
