package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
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
	flags := flag.NewFlagSet("update", flag.ContinueOnError)

	memory := flags.Int64(
		"memory",
		0,
		"memory limit in bytes",
	)

	reservation := flags.Int64(
		"memory-reservation",
		0,
		"memory reservation in bytes",
	)

	swap := flags.Int64(
		"memory-swap",
		0,
		"memory and swap limit in bytes",
	)

	shares := flags.Uint64(
		"cpu-shares",
		0,
		"relative CPU shares",
	)

	quota := flags.Int64(
		"cpu-quota",
		0,
		"CPU quota in microseconds",
	)

	period := flags.Uint64(
		"cpu-period",
		0,
		"CPU period in microseconds",
	)

	cpus := flags.String(
		"cpuset-cpus",
		"",
		"allowed CPU cores",
	)

	mems := flags.String(
		"cpuset-mems",
		"",
		"allowed memory nodes",
	)

	pids := flags.Int64(
		"pids-limit",
		0,
		"maximum number of processes",
	)

	restart := flags.String(
		"restart",
		"",
		"container restart policy",
	)

	retries := flags.Uint64(
		"restart-retries",
		0,
		"maximum restart attempts",
	)

	if err := flags.Parse(os.Args[1:]); err != nil {
		return err
	}

	if flags.NArg() != 1 {
		return fmt.Errorf(
			"usage: update [options] <container>",
		)
	}

	set := make(map[string]bool)

	flags.Visit(func(f *flag.Flag) {
		set[f.Name] = true
	})

	if len(set) == 0 {
		return fmt.Errorf(
			"at least one update option is required",
		)
	}

	resources := &container.ResourceLimits{}

	if set["memory"] ||
		set["memory-reservation"] ||
		set["memory-swap"] {

		resources.Memory = &container.MemoryResources{}

		if set["memory"] {
			resources.Memory.Limit = memory
		}

		if set["memory-reservation"] {
			resources.Memory.Reservation = reservation
		}

		if set["memory-swap"] {
			resources.Memory.Swap = swap
		}
	}

	if set["cpu-shares"] ||
		set["cpu-quota"] ||
		set["cpu-period"] ||
		set["cpuset-cpus"] ||
		set["cpuset-mems"] {

		resources.CPU = &container.CPUResources{}

		if set["cpu-shares"] {
			resources.CPU.Shares = shares
		}

		if set["cpu-quota"] {
			resources.CPU.Quota = quota
		}

		if set["cpu-period"] {
			resources.CPU.Period = period
		}

		if set["cpuset-cpus"] {
			resources.CPU.Cpus = *cpus
		}

		if set["cpuset-mems"] {
			resources.CPU.Mems = *mems
		}
	}

	if set["pids-limit"] {
		resources.Pids = &container.PidsResources{
			Limit: *pids,
		}
	}

	opts := container.UpdateOptions{
		Resources:     resources,
		RestartPolicy: *restart,
	}

	if set["restart-retries"] {
		opts.RestartRetries = retries
	}

	id := flags.Arg(0)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer stop()

	ctx, cancel := context.WithTimeout(
		ctx,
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

	before, err := cli.Containers().Inspect(ctx, id)
	if err != nil {
		return err
	}

	fmt.Println("Before update:")
	printResources(before)

	if err := cli.Containers().Update(ctx, id, opts); err != nil {
		return err
	}

	fmt.Printf("\nContainer %s updated successfully\n", id)

	after, err := cli.Containers().Inspect(ctx, id)
	if err != nil {
		return err
	}

	fmt.Println("\nAfter update:")
	printResources(after)

	if before.State != nil && after.State != nil {
		fmt.Printf(
			"\nPID unchanged: %t\n",
			before.State.PID == after.State.PID,
		)
	}

	return nil
}

func printResources(info container.Inspect) {
	fmt.Printf("ID:   %s\n", info.ID)
	fmt.Printf("Name: %s\n", info.Name)

	if info.State != nil {
		fmt.Printf("State: %s\n", info.State.Status)
		fmt.Printf("PID:   %d\n", info.State.PID)
	}

	if info.HostConfig == nil {
		return
	}

	host := info.HostConfig

	fmt.Printf(
		"Memory:             %s\n",
		formatBytes(host.Memory),
	)

	fmt.Printf(
		"Memory reservation: %s\n",
		formatBytes(host.MemoryReservation),
	)

	fmt.Printf(
		"Memory swap:        %s\n",
		formatBytes(host.MemorySwap),
	)

	fmt.Printf("CPU shares:         %d\n", host.CPUShares)
	fmt.Printf("CPU quota:          %d\n", host.CPUQuota)
	fmt.Printf("CPU period:         %d\n", host.CPUPeriod)
	fmt.Printf("CPU set:            %s\n", host.CPUSetCPUs)
	fmt.Printf("Memory nodes:       %s\n", host.CPUSetMems)
	fmt.Printf("PIDs limit:         %d\n", host.PidsLimit)

	fmt.Printf(
		"Restart policy:     %s\n",
		host.RestartPolicy.Name,
	)

	fmt.Printf(
		"Restart retries:    %d\n",
		host.RestartPolicy.MaximumRetryCount,
	)

	if host.CPUQuota > 0 && host.CPUPeriod > 0 {
		cpus := float64(host.CPUQuota) /
			float64(host.CPUPeriod)

		fmt.Printf("CPU limit:          %.2f CPUs\n", cpus)
	}
}

func formatBytes(value int64) string {
	if value <= 0 {
		return strconv.FormatInt(value, 10)
	}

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
