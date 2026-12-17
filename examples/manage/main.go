package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/dbuettgen/podkit"
	"github.com/dbuettgen/podkit/api/types/container"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if len(os.Args) < 2 {
		return fmt.Errorf("usage: manage <rename|remove> [options]")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		60*time.Second,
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

	switch os.Args[1] {
	case "rename":
		if len(os.Args) != 4 {
			return fmt.Errorf(
				"usage: manage rename <container> <new-name>",
			)
		}

		id := os.Args[2]
		name := os.Args[3]

		if err := cli.Containers().Rename(ctx, id, name); err != nil {
			return err
		}

		fmt.Printf("Container %s renamed to %s\n", id, name)

	case "remove":
		flags := flag.NewFlagSet("remove", flag.ContinueOnError)

		force := flags.Bool(
			"force",
			false,
			"force container removal",
		)

		volumes := flags.Bool(
			"volumes",
			false,
			"remove anonymous volumes",
		)

		if err := flags.Parse(os.Args[2:]); err != nil {
			return err
		}

		if flags.NArg() != 1 {
			return fmt.Errorf(
				"usage: manage remove [--force] [--volumes] <container>",
			)
		}

		id := flags.Arg(0)

		reports, err := cli.Containers().Remove(
			ctx,
			id,
			container.RemoveOptions{
				Force:   *force,
				Volumes: *volumes,
			},
		)

		for _, report := range reports {
			if report.Error != "" {
				fmt.Fprintf(
					os.Stderr,
					"Container %s: %s\n",
					report.ID,
					report.Error,
				)
				continue
			}

			fmt.Printf("Container %s removed\n", report.ID)
		}

		if err != nil {
			return err
		}

	default:
		return fmt.Errorf("unknown action: %s", os.Args[1])
	}

	return nil
}
