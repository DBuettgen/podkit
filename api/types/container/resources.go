package container

// ResourceLimits describes container resource constraints.
type ResourceLimits struct {
	CPU    *CPUResources    `json:"cpu,omitempty"`
	Memory *MemoryResources `json:"memory,omitempty"`
	Pids   *PidsResources   `json:"pids,omitempty"`
}

// CPUResources describes CPU scheduling constraints.
type CPUResources struct {
	Shares *uint64 `json:"shares,omitempty"`
	Quota  *int64  `json:"quota,omitempty"`
	Period *uint64 `json:"period,omitempty"`
	Cpus   string  `json:"cpus,omitempty"`
	Mems   string  `json:"mems,omitempty"`
}

// MemoryResources describes memory constraints in bytes.
type MemoryResources struct {
	Limit       *int64 `json:"limit,omitempty"`
	Reservation *int64 `json:"reservation,omitempty"`
	Swap        *int64 `json:"swap,omitempty"`
}

// PidsResources limits the number of container processes.
type PidsResources struct {
	Limit int64 `json:"limit"`
}
