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

	"github.com/dbuettgen/podkit"
	"github.com/dbuettgen/podkit/api/types/container"
	"github.com/dbuettgen/podkit/pkg/stdcopy"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	flags := flag.NewFlagSet("logs", flag.ContinueOnError)

	follow := flags.Bool(
		"follow",
		false,
		"follow log output",
	)

	stdout := flags.Bool(
		"stdout",
		true,
		"include standard output",
	)

	stderr := flags.Bool(
		"stderr",
		true,
		"include standard error",
	)

	timestamps := flags.Bool(
		"timestamps",
		false,
		"include timestamps",
	)

	tail := flags.String(
		"tail",
		"all",
		"number of log lines",
	)

	since := flags.String(
		"since",
		"",
		"show logs since timestamp",
	)

	until := flags.String(
		"until",
		"",
		"show logs until timestamp",
	)

	raw := flags.Bool(
		"raw",
		false,
		"copy the raw stream without demultiplexing",
	)

	if err := flags.Parse(os.Args[1:]); err != nil {
		return err
	}

	if flags.NArg() != 1 {
		return fmt.Errorf(
			"usage: logs [options] <container>",
		)
	}

	if !*stdout && !*stderr {
		return fmt.Errorf(
			"at least one output stream must be enabled",
		)
	}

	id := flags.Arg(0)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer stop()

	cli, err := podkit.New(
		podkit.FromEnv,
		podkit.WithAPIVersionNegotiation(),
	)
	if err != nil {
		return err
	}
	defer cli.Close()

	stream, err := cli.Containers().Logs(
		ctx,
		id,
		container.LogsOptions{
			Follow:     *follow,
			Stdout:     *stdout,
			Stderr:     *stderr,
			Timestamps: *timestamps,
			Tail:       *tail,
			Since:      *since,
			Until:      *until,
		},
	)
	if err != nil {
		if ctx.Err() != nil {
			return nil
		}

		return err
	}
	defer stream.Close()

	if *raw {
		_, err = io.Copy(os.Stdout, stream)
	} else {
		_, err = stdcopy.StdCopy(
			os.Stdout,
			os.Stderr,
			stream,
		)
	}

	if errors.Is(err, context.Canceled) || ctx.Err() != nil {
		return nil
	}

	return err
}
