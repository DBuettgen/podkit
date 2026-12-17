package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/dbuettgen/podkit"
	"github.com/dbuettgen/podkit/api/types/image"
)

func main() {
	os.Exit(run())
}

func run() int {
	force := flag.Bool(
		"force", false,
		"Force removal, potentially removing associated containers",
	)

	ignore := flag.Bool(
		"ignore", false,
		"Ignore missing images",
	)

	lookupManifest := flag.Bool(
		"lookup-manifest", false,
		"Enable manifest list lookup",
	)

	timeout := flag.Duration(
		"timeout", 30*time.Second,
		"Operation timeout (0 disables the timeout)",
	)

	flag.Usage = func() {
		fmt.Fprintf(
			flag.CommandLine.Output(),
			"Usage: %s [options] IMAGE\n\n",
			os.Args[0],
		)

		flag.PrintDefaults()

		fmt.Fprintln(
			flag.CommandLine.Output(),
			"\nWarning: removal may also delete untagged parent images.",
		)
	}

	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		return 2
	}

	if *timeout < 0 {
		fmt.Fprintln(os.Stderr, "Timeout must not be negative")
		return 2
	}

	reference := flag.Arg(0)

	if strings.TrimSpace(reference) == "" {
		fmt.Fprintln(os.Stderr, "Image reference must not be empty")
		return 2
	}

	var opts image.RemoveOptions

	// Only explicitly supplied flags override server defaults.
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "force":
			opts.Force = force
		case "ignore":
			opts.Ignore = ignore
		case "lookup-manifest":
			opts.LookupManifest = lookupManifest
		}
	})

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

	fmt.Fprintf(os.Stderr, "Host: %s\n", cli.Host())
	fmt.Fprintf(os.Stderr, "Image: %s\n", reference)

	if opts.Force != nil && *opts.Force {
		fmt.Fprintln(
			os.Stderr,
			"Warning: forced removal may remove associated containers.",
		)
	}

	started := time.Now()

	report, err := cli.Images().Remove(ctx, reference, opts)
	if err != nil {
		return reportError(err)
	}

	fmt.Fprintf(
		os.Stderr,
		"API version: %s\n",
		cli.ClientVersion(),
	)

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(report); err != nil {
		return reportError(err)
	}

	if report.ExitCode != 0 || len(report.Errors) != 0 {
		fmt.Fprintln(
			os.Stderr,
			"Server reported removal errors; see the JSON report.",
		)

		return 125
	}

	fmt.Fprintf(
		os.Stderr,
		"Removal request completed in %s\n",
		time.Since(started).Round(time.Millisecond),
	)

	fmt.Fprintln(
		os.Stderr,
		"The report may not include every image removed by the server.",
	)

	return 0
}

func reportError(err error) int {
	fmt.Fprintln(os.Stderr, err)

	switch {
	case errors.Is(err, context.Canceled):
		return 130
	case errors.Is(err, context.DeadlineExceeded):
		return 124
	default:
		return 125
	}
}
