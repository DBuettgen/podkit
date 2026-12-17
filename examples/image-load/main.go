package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/dbuettgen/podkit/client"
)

func run(ctx context.Context, archiveName string) error {
	var archive io.Reader = os.Stdin

	if archiveName != "-" {
		file, err := os.Open(archiveName)
		if err != nil {
			return err
		}
		defer file.Close()

		archive = file
	}

	cli, err := client.New(
		client.FromEnv,
		client.WithAPIVersionNegotiation(),
	)
	if err != nil {
		return err
	}
	defer cli.Close()

	if err := cli.NegotiateAPIVersion(ctx); err != nil {
		return err
	}

	report, err := cli.Images().Load(ctx, archive)
	if err != nil {
		return err
	}

	fmt.Fprintln(os.Stderr, "Host:", cli.Host())
	fmt.Fprintln(os.Stderr, "API version:", cli.ClientVersion())

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	return encoder.Encode(report)
}

func main() {
	if len(os.Args) > 2 {
		fmt.Fprintln(
			os.Stderr,
			"Usage: image-load [ARCHIVE|-]",
		)
		os.Exit(2)
	}

	archiveName := "-"

	if len(os.Args) == 2 {
		archiveName = os.Args[1]
	}

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	if err := run(ctx, archiveName); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(125)
	}
}
