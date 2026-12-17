package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/dbuettgen/podkit/client"
)

func run(ctx context.Context, reference string) error {
	cli, err := client.New(
		client.FromEnv,
		client.WithAPIVersionNegotiation(),
	)
	if err != nil {
		return err
	}
	defer cli.Close()

	history, err := cli.Images().History(ctx, reference)
	if err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "Host: %s\n", cli.Host())
	fmt.Fprintf(os.Stderr, "API version: %s\n", cli.ClientVersion())
	fmt.Fprintf(os.Stderr, "History entries: %d\n", len(history))

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	return encoder.Encode(history)
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr,
			"Usage: image-history IMAGE",
		)
		os.Exit(2)
	}

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	if err := run(ctx, os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(125)
	}
}
