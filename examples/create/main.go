package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/dbuettgen/podkit"
	"github.com/dbuettgen/podkit/api/types/container"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	cli, err := podkit.New(
		podkit.FromEnv,
		podkit.WithAPIVersionNegotiation(),
	)
	if err != nil {
		return err
	}
	defer cli.Close()

	result, err := cli.Containers().Create(
		ctx,
		container.CreateSpec{
			Name:  "podkit-created",
			Image: "docker.io/library/nginx:alpine",
			Env: map[string]string{
				"APP_ENV": "production",
			},
			Labels: map[string]string{
				"app": "podkit",
			},
			PortMappings: []container.PortMapping{
				{
					HostIP:        "127.0.0.1",
					HostPort:      18081,
					ContainerPort: 80,
					Protocol:      "tcp",
				},
			},
		},
	)
	if err != nil {
		return err
	}

	fmt.Println("Container created")
	fmt.Printf("ID: %s\n", result.ID)

	for _, warning := range result.Warnings {
		fmt.Printf("Warning: %s\n", warning)
	}

	return nil
}
