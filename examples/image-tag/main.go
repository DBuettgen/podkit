package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/client"
)

func run() error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	reference := os.Args[1]

	opts := image.TagOptions{
		Repository: os.Args[2],
	}

	if len(os.Args) == 4 {
		opts.Tag = os.Args[3]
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

	if err := cli.Images().Tag(ctx, reference, opts); err != nil {
		return err
	}

	fmt.Println("Host:", cli.Host())
	fmt.Println("API version:", cli.ClientVersion())
	fmt.Println("Source:", reference)
	fmt.Println("Repository:", opts.Repository)

	if opts.Tag != "" {
		fmt.Println("Requested tag:", opts.Tag)
	}

	fmt.Println("Image tagging completed successfully")

	return nil
}

func main() {
	if len(os.Args) < 3 || len(os.Args) > 4 {
		fmt.Fprintln(
			os.Stderr,
			"Usage: image-tag SOURCE REPOSITORY [TAG]",
		)
		os.Exit(2)
	}

	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(125)
	}
}
