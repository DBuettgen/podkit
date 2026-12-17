package main

import (
	"context"
	"fmt"
	"log"
	"os"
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
	if len(os.Args) != 3 {
		return fmt.Errorf(
			"usage: lifecycle <start|stop|restart> <container>",
		)
	}

	action := os.Args[1]
	id := os.Args[2]

	ctx, cancel := context.WithTimeout(
		context.Background(),
		60*time.Second,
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

	switch action {
	case "start":
		err = cli.Containers().Start(ctx, id)

	case "stop":
		err = cli.Containers().Stop(
			ctx,
			id,
			container.StopOptions{},
		)

	case "restart":
		err = cli.Containers().Restart(
			ctx,
			id,
			container.RestartOptions{},
		)

	default:
		return fmt.Errorf("unknown action: %s", action)
	}

	if err != nil {
		return err
	}

	fmt.Printf("Container %s: %s successful\n", id, action)

	info, err := cli.Containers().Inspect(ctx, id)
	if err != nil {
		return fmt.Errorf("inspect after %s: %w", action, err)
	}

	if info.State != nil {
		fmt.Printf("State:   %s\n", info.State.Status)
		fmt.Printf("Running: %t\n", info.State.Running)
		fmt.Printf("PID:     %d\n", info.State.PID)
	}

	return nil
}
