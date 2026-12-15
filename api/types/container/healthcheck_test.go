package container

import "testing"

func TestHealthCheckResultIsHealthy(t *testing.T) {
	tests := []struct {
		name   string
		status HealthStatus
		want   bool
	}{
		{
			name:   "healthy",
			status: HealthStatusHealthy,
			want:   true,
		},
		{
			name:   "unhealthy",
			status: HealthStatusUnhealthy,
		},
		{
			name:   "starting",
			status: HealthStatusStarting,
		},
		{
			name:   "unknown",
			status: HealthStatus("unknown"),
		},
		{
			name: "empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := HealthCheckResult{
				Status: tt.status,
			}

			if got := result.IsHealthy(); got != tt.want {
				t.Errorf(
					"IsHealthy() = %t, want %t",
					got,
					tt.want,
				)
			}
		})
	}
}
