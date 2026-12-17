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
	policy := flag.String(
		"policy", "",
		"pull policy: always, missing, never, newer",
	)

	arch := flag.String("arch", "", "target architecture")
	targetOS := flag.String("os", "", "target operating system")
	variant := flag.String("variant", "", "target architecture variant")

	allTags := flag.Bool("all-tags", false, "pull all repository tags")
	tlsVerify := flag.Bool("tls-verify", true, "verify registry TLS")
	retry := flag.Uint64("retry", 0, "number of retry attempts")
	retryDelay := flag.Duration("retry-delay", 0, "delay between retries")

	timeout := flag.Duration(
		"timeout",
		0,
		"maximum pull duration (0 disables timeout)",
	)

	flag.Usage = func() {
		fmt.Fprintln(
			os.Stderr,
			"usage: image-pull [options] <image>",
		)

		flag.PrintDefaults()
	}

	flag.Parse()

	if flag.NArg() != 1 || *timeout < 0 {
		flag.Usage()
		return 125
	}

	reference := flag.Arg(0)

	opts := image.PullOptions{
		Policy:       image.PullPolicy(*policy),
		Architecture: *arch,
		OS:           *targetOS,
		Variant:      *variant,
		AllTags:      *allTags,
		RetryDelay:   *retryDelay,
	}

	// Preserve server defaults unless explicitly overridden.
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "tls-verify":
			opts.TLSVerify = tlsVerify
		case "retry":
			opts.Retry = retry
		}
	})

	username := os.Getenv("REGISTRY_USERNAME")
	password := os.Getenv("REGISTRY_PASSWORD")
	address := os.Getenv("REGISTRY_SERVER")

	if username != "" || password != "" {
		opts.Auth = &registry.AuthConfig{
			Username:      username,
			Password:      password,
			ServerAddress: address,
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
		fmt.Fprintln(os.Stderr, err)
		return 125
	}
	defer cli.Close()

	started := time.Now()

	fmt.Fprintf(os.Stderr, "Host: %s\n", cli.Host())
	fmt.Fprintf(os.Stderr, "Pulling: %s\n", reference)

	stream, err := cli.Images().Pull(ctx, reference, opts)
	if err != nil {
		return reportError(err)
	}
	defer stream.Close()

	fmt.Fprintf(
		os.Stderr,
		"API version: %s\n\n",
		cli.ClientVersion(),
	)

	var imageIDs []string
	seen := make(map[string]struct{})

	addImage := func(id string) {
		if id == "" {
			return
		}

		if _, exists := seen[id]; exists {
			return
		}

		seen[id] = struct{}{}
		imageIDs = append(imageIDs, id)
	}

	for {
		report, err := stream.Next()

		if errors.Is(err, io.EOF) {
			break
		}

		if report.Stream != "" {
			fmt.Fprint(os.Stderr, report.Stream)
		}

		if err != nil {
			return reportError(err)
		}

		if report.Progress != nil {
			printProgress(report.Progress)
		}

		for _, id := range report.Images {
			addImage(id)
		}

		addImage(report.ID)
	}

	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr, "Pull completed successfully")
	fmt.Fprintf(os.Stderr, "Images: %d\n", len(imageIDs))

	fmt.Fprintf(
		os.Stderr,
		"Duration: %s\n",
		time.Since(started).Round(time.Millisecond),
	)

	// Write image IDs to stdout for shell integration.
	for _, id := range imageIDs {
		fmt.Println(id)
	}

	return 0
}

func printProgress(progress *image.PullProgress) {
	if progress.Total > 0 {
		percentage := float64(progress.Current) /
			float64(progress.Total) * 100

		fmt.Fprintf(
			os.Stderr,
			"%s: %s / %s (%.1f%%) [%s]\n",
			progress.ProgressComponentID,
			formatBytes(progress.Current),
			formatBytes(uint64(progress.Total)),
			percentage,
			progress.Status,
		)

		return
	}

	fmt.Fprintf(
		os.Stderr,
		"%s: %s [%s]\n",
		progress.ProgressComponentID,
		formatBytes(progress.Current),
		progress.Status,
	)
}

func formatBytes(size uint64) string {
	const unit = 1024

	if size < unit {
		return fmt.Sprintf("%d B", size)
	}

	div, exp := uint64(unit), 0

	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	return fmt.Sprintf(
		"%.2f %ciB",
		float64(size)/float64(div),
		"KMGTPE"[exp],
	)
}

func reportError(err error) int {
	switch {
	case errors.Is(err, context.Canceled):
		fmt.Fprintln(os.Stderr, "Pull canceled")
		return 130

	case errors.Is(err, context.DeadlineExceeded):
		fmt.Fprintln(os.Stderr, "Pull timed out")
		return 124

	default:
		fmt.Fprintln(os.Stderr, err)
		return 125
	}
}
