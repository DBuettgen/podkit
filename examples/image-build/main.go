package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/dbuettgen/podkit"
	"github.com/dbuettgen/podkit/api/types/image"
	"github.com/dbuettgen/podkit/api/types/registry"
)

func main() {
	os.Exit(run())
}

func run() int {
	containerfile := flag.String(
		"file", "", "Containerfile path within the TAR context",
	)

	tags := flag.String(
		"tags", "", "Comma-separated image tags",
	)

	target := flag.String(
		"target", "", "Target build stage",
	)

	format := flag.String(
		"format", "", "Output format: oci, docker or a manifest MIME type",
	)

	platform := flag.String(
		"platform", "", "Target platform",
	)

	pullPolicy := flag.String(
		"pull-policy", "", "Base image pull policy",
	)

	noCache := flag.Bool(
		"no-cache", false, "Disable build cache",
	)

	layers := flag.Bool(
		"layers", false, "Enable intermediate layer caching",
	)

	remove := flag.Bool(
		"rm", true, "Remove intermediate containers",
	)

	forceRemove := flag.Bool(
		"force-rm", false, "Remove intermediate containers on failure",
	)

	tlsVerify := flag.Bool(
		"tls-verify", true, "Verify registry TLS certificates",
	)

	quiet := flag.Bool(
		"quiet", false, "Suppress build progress",
	)

	timeout := flag.Duration(
		"timeout", 0, "Build timeout",
	)

	buildArgs := make(map[string]string)
	labels := make(map[string]string)

	flag.Func("build-arg", "Build argument (KEY=VALUE)", func(value string) error {
		return setKeyValue(buildArgs, value)
	})

	flag.Func("label", "Image label (KEY=VALUE)", func(value string) error {
		return setKeyValue(labels, value)
	})

	flag.Usage = func() {
		fmt.Fprintf(
			os.Stderr,
			"Usage: %s [options] <context.tar|->\n\n",
			os.Args[0],
		)
		flag.PrintDefaults()
	}

	flag.Parse()

	if flag.NArg() != 1 || *timeout < 0 {
		flag.Usage()
		return 2
	}

	opts := image.BuildOptions{
		Containerfile: *containerfile,
		BuildArgs:     buildArgs,
		Labels:        labels,
		Target:        *target,
		Platform:      *platform,
		PullPolicy:    image.PullPolicy(*pullPolicy),
	}

	if *tags != "" {
		for _, tag := range strings.Split(*tags, ",") {
			tag = strings.TrimSpace(tag)
			if tag == "" {
				fmt.Fprintln(os.Stderr, "image tag must not be empty")
				return 2
			}

			opts.Tags = append(opts.Tags, tag)
		}
	}

	switch *format {
	case "oci":
		opts.Format = image.BuildFormatOCI
	case "docker":
		opts.Format = image.BuildFormatDocker
	default:
		opts.Format = image.BuildFormat(*format)
	}

	// Only explicitly supplied flags override server defaults.
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "no-cache":
			opts.NoCache = noCache
		case "layers":
			opts.Layers = layers
		case "rm":
			opts.Remove = remove
		case "force-rm":
			opts.ForceRemove = forceRemove
		case "tls-verify":
			opts.TLSVerify = tlsVerify
		case "quiet":
			opts.Quiet = quiet
		}
	})

	server := os.Getenv("REGISTRY_SERVER")
	username := os.Getenv("REGISTRY_USERNAME")
	password := os.Getenv("REGISTRY_PASSWORD")

	if username != "" || password != "" {
		if server == "" {
			fmt.Fprintln(
				os.Stderr,
				"REGISTRY_SERVER is required for registry authentication",
			)
			return 2
		}

		opts.AuthConfigs = registry.AuthConfigs{
			server: {
				Username: username,
				Password: password,
			},
		}
	}

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer cancel()

	if *timeout > 0 {
		var timeoutCancel context.CancelFunc

		ctx, timeoutCancel = context.WithTimeout(ctx, *timeout)
		defer timeoutCancel()
	}

	var buildContext io.Reader = os.Stdin

	if flag.Arg(0) != "-" {
		file, err := os.Open(flag.Arg(0))
		if err != nil {
			return reportError(err)
		}

		defer file.Close()

		buildContext = file
	}

	cli, err := podkit.New(
		podkit.FromEnv,
		podkit.WithAPIVersionNegotiation(),
	)
	if err != nil {
		return reportError(err)
	}
	defer cli.Close()

	started := time.Now()

	fmt.Fprintf(os.Stderr, "Host: %s\n", cli.Host())
	fmt.Fprintf(os.Stderr, "Context: %s\n", flag.Arg(0))

	stream, err := cli.Images().Build(ctx, buildContext, opts)
	if err != nil {
		return reportError(err)
	}
	defer stream.Close()

	fmt.Fprintf(
		os.Stderr,
		"API version: %s\n",
		cli.ClientVersion(),
	)

	for {
		report, err := stream.Next()

		if report.Stream != "" && !*quiet {
			fmt.Fprint(os.Stderr, report.Stream)
		}

		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return reportError(err)
		}
	}

	imageID := stream.ImageID()
	if imageID == "" {
		return reportError(errors.New("build completed without an image ID"))
	}

	fmt.Fprintf(
		os.Stderr,
		"Build completed in %s\n",
		time.Since(started).Round(time.Millisecond),
	)

	fmt.Println(imageID)

	return 0
}

func setKeyValue(values map[string]string, input string) error {
	key, value, ok := strings.Cut(input, "=")
	if !ok || key == "" {
		return fmt.Errorf("expected KEY=VALUE")
	}

	values[key] = value

	return nil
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
