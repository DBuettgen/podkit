package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/dbuettgen/podkit"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if len(os.Args) != 2 {
		return fmt.Errorf("usage: inspect <container>")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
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

	info, err := cli.Containers().Inspect(ctx, os.Args[1])
	if err != nil {
		return err
	}

	fmt.Printf("ID:       %s\n", info.ID)
	fmt.Printf("Name:     %s\n", info.Name)
	fmt.Printf("Image:    %s\n", info.ImageName)
	fmt.Printf("Created:  %s\n", info.Created.Format(time.RFC3339))
	fmt.Printf("Runtime:  %s\n", info.OCIRuntime)
	fmt.Printf("Restarts: %d\n", info.RestartCount)

	if info.State != nil {
		fmt.Printf("State:    %s\n", info.State.Status)
		fmt.Printf("Running:  %t\n", info.State.Running)
		fmt.Printf("PID:      %d\n", info.State.PID)
		fmt.Printf("ExitCode: %d\n", info.State.ExitCode)
	}

	if info.HostConfig != nil {
		fmt.Println("\nResources:")
		fmt.Printf("  Memory:    %d bytes\n", info.HostConfig.Memory)
		fmt.Printf("  CPU quota: %d\n", info.HostConfig.CPUQuota)
		fmt.Printf("  Restart:   %s\n", info.HostConfig.RestartPolicy.Name)
	}

	if info.Config != nil {
		fmt.Println("\nConfiguration:")
		fmt.Printf("  Entrypoint: %v\n", info.Config.Entrypoint)
		fmt.Printf("  Command:    %v\n", info.Config.Cmd)
		fmt.Printf("  Labels:     %v\n", info.Config.Labels)
	}

	if info.NetworkSettings != nil {
		fmt.Println("\nNetworks:")

		for name, network := range info.NetworkSettings.Networks {
			if network == nil {
				continue
			}

			fmt.Printf("  %s: %s\n", name, network.IPAddress)
		}

		fmt.Println("\nPorts:")

		for port, bindings := range info.NetworkSettings.Ports {
			for _, binding := range bindings {
				fmt.Printf(
					"  %s:%s -> %s\n",
					binding.HostIP,
					binding.HostPort,
					port,
				)
			}
		}
	}

	return nil
}
