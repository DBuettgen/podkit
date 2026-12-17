package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/client"
)

func run(args []string, all bool) error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	opts := image.UntagOptions{
		All: all,
	}

	if !all {
		opts.Repository = args[1]

		if len(args) == 3 {
			opts.Tag = args[2]
		}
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

	if err := cli.Images().Untag(ctx, args[0], opts); err != nil {
		return err
	}

	fmt.Println("Host:", cli.Host())
	fmt.Println("API version:", cli.ClientVersion())
	fmt.Println("Image:", args[0])
	fmt.Println("Image untagging completed successfully")

	return nil
}

func main() {
	all := flag.Bool("all", false, "Remove every tag from the image")

	flag.Usage = func() {
		fmt.Fprintln(os.Stderr,
			"Usage: image-untag SOURCE REPOSITORY [TAG]")
		fmt.Fprintln(os.Stderr,
			"       image-untag -all SOURCE")
		flag.PrintDefaults()
	}

	flag.Parse()

	args := flag.Args()

	if (*all && len(args) != 1) ||
		(!*all && (len(args) < 2 || len(args) > 3)) {
		flag.Usage()
		os.Exit(2)
	}

	if err := run(args, *all); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(125)
	}
}
