package container

// NetworkSettings describes container network connectivity.
type NetworkSettings struct {
	NetworkConfig
	Bridge      string                        `json:"Bridge"`
	SandboxID   string                        `json:"SandboxID"`
	SandboxKey  string                        `json:"SandboxKey"`
	HairpinMode bool                          `json:"HairpinMode"`
	Ports       map[string][]PortBinding      `json:"Ports"`
	Networks    map[string]*NetworkAttachment `json:"Networks"`
}

// NetworkConfig describes network addresses and gateways.
type NetworkConfig struct {
	EndpointID          string `json:"EndpointID"`
	Gateway             string `json:"Gateway"`
	IPAddress           string `json:"IPAddress"`
	IPPrefixLen         int    `json:"IPPrefixLen"`
	IPv6Gateway         string `json:"IPv6Gateway"`
	GlobalIPv6Address   string `json:"GlobalIPv6Address"`
	GlobalIPv6PrefixLen int    `json:"GlobalIPv6PrefixLen"`
	MacAddress          string `json:"MacAddress"`
}

// NetworkAttachment describes a container's connection to a network.
type NetworkAttachment struct {
	NetworkConfig
	NetworkID  string            `json:"NetworkID"`
	Aliases    []string          `json:"Aliases"`
	DNSNames   []string          `json:"DNSNames"`
	Links      []string          `json:"Links"`
	DriverOpts map[string]string `json:"DriverOpts"`
	IPAMConfig map[string]string `json:"IPAMConfig"`
}

// PortBinding describes a published container port.
type PortBinding struct {
	HostIP   string `json:"HostIp"`
	HostPort string `json:"HostPort"`
}
