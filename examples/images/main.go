package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/dbuettgen/podkit"
	"github.com/dbuettgen/podkit/api/types/filters"
	"github.com/dbuettgen/podkit/api/types/image"
)

type filterFlags struct {
	args filters.Args
}

func (f *filterFlags) String() string {
	if f == nil || f.args == nil {
		return ""
	}

	value, _ := f.args.Encode()

	return value
}

func (f *filterFlags) Set(value string) error {
	key, val, ok := strings.Cut(value, "=")

	if !ok || key == "" || val == "" {
		return fmt.Errorf(
			"invalid filter %q: expected key=value",
			value,
		)
	}

	if f.args == nil {
		f.args = filters.New()
	}

	f.args.Add(key, val)

	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	all := flag.Bool(
		"all",
		false,
		"Include intermediate images",
	)

	noTrunc := flag.Bool(
		"no-trunc",
		false,
		"Display full image IDs",
	)

	var filterValues filterFlags

	flag.Var(
		&filterValues,
		"filter",
		"Filter images using key=value (repeatable)",
	)

	flag.Parse()

	if flag.NArg() != 0 {
		return fmt.Errorf(
			"usage: images [--all] [--no-trunc] [--filter key=value]",
		)
	}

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

	images, err := cli.Images().List(
		ctx,
		image.ListOptions{
			All:     *all,
			Filters: filterValues.args,
		},
	)
	if err != nil {
		return err
	}

	fmt.Printf("Host: %s\n", cli.Host())
	fmt.Printf("API version: %s\n", cli.ClientVersion())
	fmt.Printf("Images: %d\n\n", len(images))

	if len(images) == 0 {
		fmt.Println("No images found.")
		return nil
	}

	writer := tabwriter.NewWriter(
		os.Stdout,
		0,
		4,
		3,
		' ',
		0,
	)

	fmt.Fprintln(
		writer,
		"IMAGE ID\tREFERENCES\tCREATED\tSIZE\tCONTAINERS",
	)

	for _, img := range images {
		id := img.ID

		if !*noTrunc {
			id = strings.TrimPrefix(id, "sha256:")

			if len(id) > 12 {
				id = id[:12]
			}
		}

		references := img.RepoTags

		if len(references) == 0 {
			references = img.Names
		}

		names := strings.Join(references, ", ")

		if names == "" {
			names = "<none>"
		}

		created := "N/A"

		if !img.Created.IsZero() {
			created = img.Created.Format(time.RFC3339)
		}

		fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%s\t%d\n",
			id,
			names,
			created,
			formatBytes(img.Size),
			img.Containers,
		)
	}

	return writer.Flush()
}

func formatBytes(size int64) string {
	if size < 0 {
		return "N/A"
	}

	const unit = 1024

	if size < unit {
		return fmt.Sprintf("%d B", size)
	}

	div, exp := int64(unit), 0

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
