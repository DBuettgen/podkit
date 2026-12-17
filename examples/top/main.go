package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"text/tabwriter"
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
		return fmt.Errorf(
			"usage: top <container> [descriptors...]",
		)
	}

	id := os.Args[1]
	descriptors := os.Args[2:]

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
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

	result, err := cli.Containers().Top(
		ctx,
		id,
		container.TopOptions{
			Descriptors: descriptors,
		},
	)
	if err != nil {
		return err
	}

	fmt.Printf("Host: %s\n", cli.Host())
	fmt.Printf("API version: %s\n", cli.ClientVersion())
	fmt.Printf("Container: %s\n", id)
	fmt.Printf("Processes: %d\n\n", len(result.Processes))

	return printTop(result)
}

func printTop(result container.TopResponse) error {
	w := tabwriter.NewWriter(
		os.Stdout,
		0,
		0,
		3,
		' ',
		0,
	)

	if len(result.Titles) > 0 {
		fmt.Fprintln(
			w,
			strings.Join(result.Titles, "\t"),
		)
	}

	for _, process := range result.Processes {
		fmt.Fprintln(
			w,
			strings.Join(process, "\t"),
		)
	}

	return w.Flush()
}
