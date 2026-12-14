package container

import "github.com/dbuettgen/podkit/api/types/common"

// Config describes the container configuration.
type Config struct {
	Hostname      string              `json:"Hostname"`
	DomainName    string              `json:"Domainname"`
	User          string              `json:"User"`
	Image         string              `json:"Image"`
	WorkingDir    string              `json:"WorkingDir"`
	Entrypoint    common.StringSlice  `json:"Entrypoint"`
	Cmd           []string            `json:"Cmd"`
	Env           []string            `json:"Env"`
	Labels        map[string]string   `json:"Labels"`
	Annotations   map[string]string   `json:"Annotations"`
	ExposedPorts  map[string]struct{} `json:"ExposedPorts"`
	Volumes       map[string]struct{} `json:"Volumes"`
	Tty           bool                `json:"Tty"`
	OpenStdin     bool                `json:"OpenStdin"`
	StdinOnce     bool                `json:"StdinOnce"`
	AttachStdin   bool                `json:"AttachStdin"`
	AttachStdout  bool                `json:"AttachStdout"`
	AttachStderr  bool                `json:"AttachStderr"`
	StopTimeout   uint                `json:"StopTimeout"`
	Timeout       uint                `json:"Timeout"`
	CreateCommand []string            `json:"CreateCommand"`
	Healthcheck   *HealthConfig       `json:"Healthcheck"`
}

// HealthConfig describes a container health check.
type HealthConfig struct {
	Test        []string `json:"Test"`
	Interval    int64    `json:"Interval"`
	Timeout     int64    `json:"Timeout"`
	StartPeriod int64    `json:"StartPeriod"`
	Retries     int      `json:"Retries"`
}
