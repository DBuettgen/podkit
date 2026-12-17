package main

import (
	"context"
	"fmt"
	"log"
	"os"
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
	if len(os.Args) != 2 {
		return fmt.Errorf(
			"usage: diff <container>",
		)
	}

	id := os.Args[1]

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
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

	changes, err := cli.Containers().Diff(ctx, id)
	if err != nil {
		return err
	}

	fmt.Printf("Host: %s\n", cli.Host())
	fmt.Printf("API version: %s\n", cli.ClientVersion())
	fmt.Printf("Container: %s\n", id)
	fmt.Printf("Changes: %d\n\n", len(changes))

	if len(changes) == 0 {
		fmt.Println("No filesystem changes.")
		return nil
	}

	return printChanges(changes)
}

func printChanges(changes []container.Change) error {
	w := tabwriter.NewWriter(
		os.Stdout,
		0,
		0,
		3,
		' ',
		0,
	)

	fmt.Fprintln(w, "TYPE\tPATH")

	var added int
	var modified int
	var deleted int
	var unknown int

	for _, change := range changes {
		switch change.Kind {
		case container.ChangeAdded:
			added++

		case container.ChangeModified:
			modified++

		case container.ChangeDeleted:
			deleted++

		default:
			unknown++
		}

		fmt.Fprintf(
			w,
			"%s\t%q\n",
			change.Kind,
			change.Path,
		)
	}

	if err := w.Flush(); err != nil {
		return err
	}

	fmt.Println("\nSummary:")
	fmt.Printf("  Added:    %d\n", added)
	fmt.Printf("  Modified: %d\n", modified)
	fmt.Printf("  Deleted:  %d\n", deleted)

	if unknown > 0 {
		fmt.Printf("  Unknown:  %d\n", unknown)
	}

	return nil
}
