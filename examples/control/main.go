package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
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
	if len(os.Args) < 3 || len(os.Args) > 4 {
		return fmt.Errorf(
			"usage: control <pause|unpause|kill|wait> <container> [value]",
		)
	}

	action := os.Args[1]
	id := os.Args[2]

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer stop()

	ctx, cancel := context.WithTimeout(
		ctx,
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
	case "pause":
		if len(os.Args) != 3 {
			return fmt.Errorf("usage: control pause <container>")
		}

		err = cli.Containers().Pause(ctx, id)

	case "unpause":
		if len(os.Args) != 3 {
			return fmt.Errorf("usage: control unpause <container>")
		}

		err = cli.Containers().Unpause(ctx, id)

	case "kill":
		opts := container.KillOptions{}

		if len(os.Args) == 4 {
			opts.Signal = os.Args[3]
		}

		err = cli.Containers().Kill(ctx, id, opts)

	case "wait":
		opts := container.WaitOptions{}

		if len(os.Args) == 4 {
			opts.Conditions = []container.WaitCondition{
				container.WaitCondition(os.Args[3]),
			}
		}

		fmt.Printf("Waiting for container %s...\n", id)

		code, err := cli.Containers().Wait(ctx, id, opts)
		if err != nil {
			return err
		}

		fmt.Printf("Wait result: %d\n", code)

		return nil

	default:
		return fmt.Errorf("unknown action: %s", action)
	}

	if err != nil {
		return err
	}

	fmt.Printf("Container %s: %s successful\n", id, action)

	info, err := cli.Containers().Inspect(ctx, id)
	if err != nil {
		return err
	}

	if info.State != nil {
		fmt.Printf("State:   %s\n", info.State.Status)
		fmt.Printf("Running: %t\n", info.State.Running)
		fmt.Printf("Paused:  %t\n", info.State.Paused)
		fmt.Printf("PID:     %d\n", info.State.PID)
		fmt.Printf("Exit:    %d\n", info.State.ExitCode)
	}

	return nil
}
