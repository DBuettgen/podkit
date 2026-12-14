package container

// HostConfig describes host-side container settings.
type HostConfig struct {
	Binds             []string                 `json:"Binds"`
	NetworkMode       string                   `json:"NetworkMode"`
	PortBindings      map[string][]PortBinding `json:"PortBindings"`
	RestartPolicy     RestartPolicy            `json:"RestartPolicy"`
	AutoRemove        bool                     `json:"AutoRemove"`
	Privileged        bool                     `json:"Privileged"`
	ReadonlyRootfs    bool                     `json:"ReadonlyRootfs"`
	CapAdd            []string                 `json:"CapAdd"`
	CapDrop           []string                 `json:"CapDrop"`
	SecurityOpt       []string                 `json:"SecurityOpt"`
	CgroupManager     string                   `json:"CgroupManager"`
	CgroupMode        string                   `json:"CgroupMode"`
	CgroupParent      string                   `json:"CgroupParent"`
	IPCMode           string                   `json:"IpcMode"`
	PIDMode           string                   `json:"PidMode"`
	UTSMode           string                   `json:"UTSMode"`
	UsernsMode        string                   `json:"UsernsMode"`
	Runtime           string                   `json:"Runtime"`
	ShmSize           int64                    `json:"ShmSize"`
	NanoCPUs          int64                    `json:"NanoCpus"`
	CPUShares         uint64                   `json:"CpuShares"`
	CPUPeriod         uint64                   `json:"CpuPeriod"`
	CPUQuota          int64                    `json:"CpuQuota"`
	CPUSetCPUs        string                   `json:"CpusetCpus"`
	CPUSetMems        string                   `json:"CpusetMems"`
	Memory            int64                    `json:"Memory"`
	MemorySwap        int64                    `json:"MemorySwap"`
	MemoryReservation int64                    `json:"MemoryReservation"`
	PidsLimit         int64                    `json:"PidsLimit"`
	OOMScoreAdj       int                      `json:"OomScoreAdj"`
	OOMKillDisable    bool                     `json:"OomKillDisable"`
	Tmpfs             map[string]string        `json:"Tmpfs"`
	LogConfig         *LogConfig               `json:"LogConfig"`
}

// RestartPolicy describes automatic container restarts.
type RestartPolicy struct {
	Name              string `json:"Name"`
	MaximumRetryCount uint   `json:"MaximumRetryCount"`
}

// LogConfig describes the container logging configuration.
type LogConfig struct {
	Type   string            `json:"Type"`
	Config map[string]string `json:"Config"`
	Path   string            `json:"Path"`
}
