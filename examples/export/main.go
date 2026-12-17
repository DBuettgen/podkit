package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/dbuettgen/podkit"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	output := flag.String(
		"output",
		"-",
		"output TAR file, or - for stdout",
	)

	flag.Parse()

	if flag.NArg() != 1 {
		return fmt.Errorf(
			"usage: export [--output file.tar] <container>",
		)
	}

	id := flag.Arg(0)

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer cancel()

	cli, err := podkit.New(
		podkit.FromEnv,
		podkit.WithAPIVersionNegotiation(),
	)
	if err != nil {
		return err
	}
	defer cli.Close()

	started := time.Now()

	stream, err := cli.Containers().Export(ctx, id)
	if err != nil {
		return err
	}
	defer stream.Close()

	fmt.Fprintf(os.Stderr, "Host: %s\n", cli.Host())
	fmt.Fprintf(os.Stderr, "API version: %s\n", cli.ClientVersion())
	fmt.Fprintf(os.Stderr, "Container: %s\n", id)
	fmt.Fprintf(os.Stderr, "Output: %s\n", *output)

	var written int64

	if *output == "-" {
		written, err = io.Copy(os.Stdout, stream)
	} else {
		written, err = writeArchive(*output, stream)
	}

	if err != nil {
		return fmt.Errorf("export container: %w", err)
	}

	fmt.Fprintf(
		os.Stderr,
		"Exported: %d bytes (%.2f MiB)\n",
		written,
		float64(written)/(1024*1024),
	)

	fmt.Fprintf(
		os.Stderr,
		"Duration: %s\n",
		time.Since(started).Round(time.Millisecond),
	)

	return nil
}

func writeArchive(
	path string,
	src io.Reader,
) (int64, error) {
	dir := filepath.Dir(path)

	file, err := os.CreateTemp(
		dir,
		".podkit-export-*.tar",
	)
	if err != nil {
		return 0, err
	}

	defer os.Remove(file.Name())

	written, copyErr := io.Copy(file, src)
	closeErr := file.Close()

	if err := errors.Join(copyErr, closeErr); err != nil {
		return written, err
	}

	if err := os.Rename(file.Name(), path); err != nil {
		return written, err
	}

	return written, nil
}
