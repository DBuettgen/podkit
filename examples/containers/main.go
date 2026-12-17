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

	containers, err := cli.Containers().List(
		ctx,
		container.ListOptions{
			All: true,
		},
	)
	if err != nil {
		return err
	}

	fmt.Printf("Host: %s\n", cli.Host())
	fmt.Printf("API version: %s\n", cli.ClientVersion())
	fmt.Printf("Containers: %d\n\n", len(containers))

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)

	fmt.Fprintln(w, "CONTAINER ID\tIMAGE\tSTATE\tNAMES")

	for _, ctr := range containers {
		id := ctr.ID

		if len(id) > 12 {
			id = id[:12]
		}

		fmt.Fprintf(
			w,
			"%s\t%s\t%s\t%s\n",
			id,
			ctr.Image,
			ctr.State,
			strings.Join(ctr.Names, ", "),
		)
	}

	return w.Flush()
}
