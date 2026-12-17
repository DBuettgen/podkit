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
	flags := flag.NewFlagSet("stats", flag.ContinueOnError)

	all := flags.Bool(
		"all",
		false,
		"include non-running containers",
	)

	stream := flags.Bool(
		"stream",
		false,
		"continuously stream statistics",
	)

	interval := flags.Int(
		"interval",
		0,
		"reporting interval in seconds",
	)

	if err := flags.Parse(os.Args[1:]); err != nil {
		return err
	}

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

	stats, err := cli.Containers().Stats(
		ctx,
		container.StatsOptions{
			Containers: flags.Args(),
			All:        *all,
			Stream:     *stream,
			Interval:   *interval,
		},
	)
	if err != nil {
		if ctx.Err() != nil {
			return nil
		}

		return err
	}
	defer stats.Close()

	fmt.Printf("Host: %s\n", cli.Host())
	fmt.Printf("API version: %s\n", cli.ClientVersion())

	for {
		report, err := stats.Next()

		if errors.Is(err, io.EOF) {
			return nil
		}

		if ctx.Err() != nil {
			return nil
		}

		if err != nil {
			return err
		}

		fmt.Printf(
			"\nStats at %s\n",
			time.Now().Format(time.RFC3339),
		)

		if err := printStats(report.Stats); err != nil {
			return err
		}
	}
}

func printStats(stats []container.Stats) error {
	if len(stats) == 0 {
		fmt.Println("No container statistics available.")
		return nil
	}

	w := tabwriter.NewWriter(
		os.Stdout,
		0,
		0,
		3,
		' ',
		0,
	)

	fmt.Fprintln(
		w,
		"CONTAINER ID\tNAME\tCPU %\tMEM USAGE / LIMIT\tMEM %\tNET I/O\tBLOCK I/O\tPIDS",
	)

	for _, stat := range stats {
		id := stat.ContainerID

		if len(id) > 12 {
			id = id[:12]
		}

		var rxBytes uint64
		var txBytes uint64

		for _, network := range stat.Network {
			rxBytes += network.RxBytes
			txBytes += network.TxBytes
		}

		networkIO := "N/A"

		if len(stat.Network) > 0 {
			networkIO = fmt.Sprintf(
				"%s / %s",
				formatBytes(rxBytes),
				formatBytes(txBytes),
			)
		}

		fmt.Fprintf(
			w,
			"%s\t%s\t%.2f%%\t%s / %s\t%.2f%%\t%s\t%s / %s\t%d\n",
			id,
			stat.Name,
			stat.CPU,
			formatBytes(stat.MemUsage),
			formatBytes(stat.MemLimit),
			stat.MemPerc,
			networkIO,
			formatBytes(stat.BlockInput),
			formatBytes(stat.BlockOutput),
			stat.PIDs,
		)
	}

	return w.Flush()
}

func formatBytes(value uint64) string {
	const unit = 1024

	if value < unit {
		return fmt.Sprintf("%d B", value)
	}

	units := []string{
		"KiB",
		"MiB",
		"GiB",
		"TiB",
		"PiB",
		"EiB",
	}

	size := float64(value)
	index := -1

	for size >= unit && index < len(units)-1 {
		size /= unit
		index++
	}

	return fmt.Sprintf("%.2f %s", size, units[index])
}
