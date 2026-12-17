package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/dbuettgen/podkit"
)

func main() {
	os.Exit(run())
}

func run() int {
	if len(os.Args) != 2 {
		fmt.Fprintln(
			os.Stderr,
			"usage: healthcheck <container>",
		)

		return 125
	}

	id := os.Args[1]

	signalCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer stop()

	ctx, cancel := context.WithTimeout(
		signalCtx,
		60*time.Second,
	)
	defer cancel()

	cli, err := podkit.New(
		podkit.FromEnv,
		podkit.WithAPIVersionNegotiation(),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 125
	}
	defer cli.Close()

	started := time.Now()

	result, err := cli.Containers().HealthCheck(ctx, id)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 125
	}

	fmt.Printf("Host: %s\n", cli.Host())
	fmt.Printf("API version: %s\n", cli.ClientVersion())
	fmt.Printf("Container: %s\n", id)
	fmt.Printf("Status: %s\n", result.Status)
	fmt.Printf("Healthy: %t\n", result.IsHealthy())
	fmt.Printf("Failing streak: %d\n", result.FailingStreak)
	fmt.Printf("Log entries: %d\n", len(result.Log))

	fmt.Printf(
		"Duration: %s\n",
		time.Since(started).Round(time.Millisecond),
	)

	for i, entry := range result.Log {
		fmt.Printf("\nHealthcheck log %d:\n", i+1)
		fmt.Printf("  Start: %s\n", entry.Start.Format(time.RFC3339Nano))
		fmt.Printf("  End: %s\n", entry.End.Format(time.RFC3339Nano))
		fmt.Printf("  Exit code: %d\n", entry.ExitCode)
		fmt.Printf("  Output: %q\n", entry.Output)
	}

	if result.IsHealthy() {
		return 0
	}

	return 1
}
