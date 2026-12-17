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
			"usage: image-exists <image>",
		)

		return 125
	}

	reference := os.Args[1]

	signalCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer stop()

	ctx, cancel := context.WithTimeout(
		signalCtx,
		10*time.Second,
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

	exists, err := cli.Images().Exists(ctx, reference)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 125
	}

	fmt.Printf("Host: %s\n", cli.Host())
	fmt.Printf("API version: %s\n", cli.ClientVersion())
	fmt.Printf("Image: %s\n", reference)
	fmt.Printf("Exists: %t\n", exists)

	if !exists {
		return 1
	}

	return 0
}
