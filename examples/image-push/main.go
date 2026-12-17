package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	"github.com/dbuettgen/podkit"
	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/api/types/registry"
)

func main() {
	os.Exit(run())
}

func run() int {
	format := flag.String(
		"format",
		"",
		"Manifest format (oci, v2s1, v2s2)",
	)

	compressionFormat := flag.String(
		"compression-format",
		"",
		"Compression format (gzip, zstd, zstd:chunked)",
	)

	compressionLevel := flag.Int(
		"compression-level",
		0,
		"Compression level",
	)

	forceCompressionFormat := flag.Bool(
		"force-compression-format",
		false,
		"Force the selected compression format",
	)

	removeSignatures := flag.Bool(
		"remove-signatures",
		false,
		"Remove existing image signatures",
	)

	tlsVerify := flag.Bool(
		"tls-verify",
		true,
		"Verify registry TLS certificates",
	)

	retry := flag.Uint64(
		"retry",
		0,
		"Number of server-side retry attempts",
	)

	retryDelay := flag.Duration(
		"retry-delay",
		0,
		"Delay between retry attempts",
	)

	timeout := flag.Duration(
		"timeout",
		0,
		"Operation timeout (0 disables the timeout)",
	)

	flag.Usage = func() {
		fmt.Fprintf(
			flag.CommandLine.Output(),
			"Usage: %s [options] SOURCE DESTINATION\n\n",
			os.Args[0],
		)

		flag.PrintDefaults()
	}

	flag.Parse()

	if flag.NArg() != 2 {
		flag.Usage()
		return 125
	}

	if *timeout < 0 {
		fmt.Fprintln(os.Stderr, "Timeout must not be negative")
		return 125
	}

	if *retryDelay < 0 {
		fmt.Fprintln(os.Stderr, "Retry delay must not be negative")
		return 125
	}

	source := flag.Arg(0)
	destination := flag.Arg(1)

	opts := image.PushOptions{
		Format: image.ManifestFormat(*format),
		CompressionFormat: image.CompressionFormat(
			*compressionFormat,
		),
		RetryDelay: *retryDelay,
	}

	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "compression-level":
			opts.CompressionLevel = compressionLevel

		case "force-compression-format":
			opts.ForceCompressionFormat = forceCompressionFormat

		case "remove-signatures":
			opts.RemoveSignatures = removeSignatures

		case "tls-verify":
			opts.TLSVerify = tlsVerify

		case "retry":
			opts.Retry = retry
		}
	})

	username := os.Getenv("REGISTRY_USERNAME")
	password := os.Getenv("REGISTRY_PASSWORD")
	server := os.Getenv("REGISTRY_SERVER")

	if username != "" || password != "" {
		opts.Auth = &registry.AuthConfig{
			Username:      username,
			Password:      password,
			ServerAddress: server,
		}
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer stop()

	if *timeout > 0 {
		var cancel context.CancelFunc

		ctx, cancel = context.WithTimeout(ctx, *timeout)
		defer cancel()
	}

	cli, err := podkit.New(
		podkit.FromEnv,
		podkit.WithAPIVersionNegotiation(),
	)
	if err != nil {
		return reportError(err)
	}
	defer cli.Close()

	fmt.Fprintf(os.Stderr, "Podman host: %s\n", cli.Host())
	fmt.Fprintf(os.Stderr, "Source: %s\n", source)
	fmt.Fprintf(os.Stderr, "Destination: %s\n", destination)

	start := time.Now()

	stream, err := cli.Images().Push(
		ctx,
		source,
		destination,
		opts,
	)
	if err != nil {
		return reportError(err)
	}
	defer stream.Close()

	fmt.Fprintf(
		os.Stderr,
		"API version: %s\n",
		cli.ClientVersion(),
	)

	var digest string

	for {
		report, err := stream.Next()

		if report.Stream != "" {
			fmt.Fprint(os.Stderr, report.Stream)
		}

		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return reportError(err)
		}

		if report.ManifestDigest != "" {
			digest = report.ManifestDigest
		}
	}

	if digest == "" {
		return reportError(
			errors.New("push completed without a manifest digest"),
		)
	}

	fmt.Fprintf(
		os.Stderr,
		"Push completed in %s\n",
		time.Since(start).Round(time.Millisecond),
	)

	fmt.Fprintln(os.Stdout, digest)

	return 0
}

func reportError(err error) int {
	switch {
	case errors.Is(err, context.Canceled):
		fmt.Fprintln(os.Stderr, "Push canceled")
		return 130

	case errors.Is(err, context.DeadlineExceeded):
		fmt.Fprintln(os.Stderr, "Push timed out")
		return 124

	default:
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 125
	}
}
