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
	"syscall"

	"github.com/dbuettgen/podkit/api/types/filters"
	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/client"
)

type filterFlags struct {
	args filters.Args
}

func (f *filterFlags) String() string {
	return fmt.Sprint(f.args)
}

func (f *filterFlags) Set(value string) error {
	key, val, ok := strings.Cut(value, "=")

	if !ok ||
		strings.TrimSpace(key) == "" ||
		strings.TrimSpace(val) == "" {
		return fmt.Errorf("invalid filter: %q", value)
	}

	if f.args == nil {
		f.args = make(filters.Args)
	}

	f.args[key] = append(f.args[key], val)

	return nil
}

func run(
	ctx context.Context,
	host string,
	opts image.PruneOptions,
) error {
	cli, err := client.New(
		client.WithHost(host),
		client.WithAPIVersionNegotiation(),
	)
	if err != nil {
		return err
	}
	defer cli.Close()

	if err := cli.NegotiateAPIVersion(ctx); err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "Host: %s\n", cli.Host())
	fmt.Fprintf(os.Stderr, "API version: %s\n", cli.ClientVersion())

	reports, err := cli.Images().Prune(ctx, opts)

	if err != nil && reports == nil {
		return err
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	return errors.Join(err, encoder.Encode(reports))
}

func main() {
	host := flag.String("host", "", "Podman API endpoint (required)")
	confirm := flag.Bool("confirm", false, "Authorize image pruning")
	all := flag.Bool("all", false, "Include unused tagged images")
	external := flag.Bool("external", false, "Include externally used images")
	buildCache := flag.Bool("build-cache", false, "Include persistent build cache")

	var filterValues filterFlags

	flag.Var(&filterValues, "filter", "Image filter in key=value format")

	flag.Parse()

	if strings.TrimSpace(*host) == "" || !*confirm || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}

	opts := image.PruneOptions{
		Confirm: *confirm,
		Filters: filterValues.args,
	}

	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "all":
			opts.All = all
		case "external":
			opts.External = external
		case "build-cache":
			opts.BuildCache = buildCache
		}
	})

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	if err := run(ctx, *host, opts); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(125)
	}
}
