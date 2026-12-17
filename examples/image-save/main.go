package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/client"
)

func run(
	ctx context.Context,
	references []string,
	many bool,
	opts image.SaveManyOptions,
) error {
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

	var stream io.ReadCloser

	if many {
		stream, err = cli.Images().SaveMany(
			ctx,
			references,
			opts,
		)
	} else {
		stream, err = cli.Images().Save(
			ctx,
			references[0],
			opts.SaveOptions,
		)
	}

	if err != nil {
		return err
	}

	fmt.Fprintln(os.Stderr, "Host:", cli.Host())
	fmt.Fprintln(os.Stderr, "API version:", cli.ClientVersion())

	written, copyErr := io.Copy(os.Stdout, stream)
	closeErr := stream.Close()

	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}

	fmt.Fprintf(
		os.Stderr,
		"Image export completed: %d bytes\n",
		written,
	)

	return nil
}

func main() {
	format := flag.String(
		"format",
		"",
		"Image export format",
	)

	compress := flag.Bool(
		"compress",
		false,
		"Enable server-side compression",
	)

	many := flag.Bool(
		"many",
		false,
		"Use the multiple-image export endpoint",
	)

	uncompressed := flag.Bool(
		"oci-accept-uncompressed-layers",
		false,
		"Allow uncompressed OCI layers in batch exports",
	)

	flag.Usage = func() {
		fmt.Fprintln(
			os.Stderr,
			"Usage: image-save [OPTIONS] IMAGE [IMAGE...]",
		)
		flag.PrintDefaults()
	}

	flag.Parse()

	references := flag.Args()

	if len(references) == 0 {
		flag.Usage()
		os.Exit(2)
	}

	useMany := *many || len(references) > 1

	opts := image.SaveManyOptions{
		SaveOptions: image.SaveOptions{
			Format: image.SaveFormat(*format),
		},
	}

	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "compress":
			opts.Compress = compress
		case "oci-accept-uncompressed-layers":
			opts.OCIAcceptUncompressedLayers = uncompressed
		}
	})

	if !useMany && opts.OCIAcceptUncompressedLayers != nil {
		fmt.Fprintln(
			os.Stderr,
			"OCI layer option requires the batch export endpoint",
		)
		os.Exit(2)
	}

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	if err := run(ctx, references, useMany, opts); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(125)
	}
}
