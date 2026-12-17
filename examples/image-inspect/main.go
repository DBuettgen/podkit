package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"time"

	"github.com/dbuettgen/podkit"
	"github.com/dbuettgen/podkit/api/types/image"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	jsonOutput := flag.Bool(
		"json",
		false,
		"Display image metadata as JSON",
	)

	showEnv := flag.Bool(
		"show-env",
		false,
		"Display image environment variables",
	)

	showHistory := flag.Bool(
		"history",
		false,
		"Display image build history",
	)

	flag.Parse()

	if flag.NArg() != 1 {
		return fmt.Errorf(
			"usage: image-inspect [--json] [--show-env] [--history] <image>",
		)
	}

	reference := flag.Arg(0)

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

	result, err := cli.Images().Inspect(ctx, reference)
	if err != nil {
		return err
	}

	if *jsonOutput {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")

		return encoder.Encode(result)
	}

	fmt.Printf("Host: %s\n", cli.Host())
	fmt.Printf("API version: %s\n", cli.ClientVersion())
	fmt.Printf("Reference: %s\n\n", reference)

	printImage(result, *showEnv, *showHistory)

	return nil
}

func printImage(
	img image.Inspect,
	showEnv bool,
	showHistory bool,
) {
	fmt.Println("Image")
	fmt.Printf("  ID:            %s\n", img.ID)
	fmt.Printf("  Digest:        %s\n", img.Digest)
	fmt.Printf("  Architecture:  %s\n", img.Architecture)
	fmt.Printf("  OS:            %s\n", img.OS)
	fmt.Printf("  Author:        %s\n", img.Author)
	fmt.Printf("  Version:       %s\n", img.Version)
	fmt.Printf("  Parent:        %s\n", img.Parent)
	fmt.Printf("  Manifest type: %s\n", img.ManifestType)
	fmt.Printf("  Size:          %s\n", formatBytes(img.Size))
	fmt.Printf("  Virtual size:  %s\n", formatBytes(img.VirtualSize))

	if !img.Created.IsZero() {
		fmt.Printf(
			"  Created:       %s\n",
			img.Created.Format(time.RFC3339),
		)
	}

	printStrings("Repository tags", img.RepoTags)
	printStrings("Repository digests", img.RepoDigests)

	if img.Config != nil {
		printConfig(img.Config, showEnv)
	}

	if img.RootFS != nil {
		fmt.Println("\nRoot filesystem")
		fmt.Printf("  Type:   %s\n", img.RootFS.Type)
		fmt.Printf("  Layers: %d\n", len(img.RootFS.Layers))

		for i, layer := range img.RootFS.Layers {
			fmt.Printf("  %d. %s\n", i+1, layer)
		}
	}

	if img.GraphDriver != nil {
		fmt.Println("\nStorage")
		fmt.Printf("  Driver: %s\n", img.GraphDriver.Name)
	}

	printMap("Labels", img.Labels)
	printMap("Annotations", img.Annotations)

	if img.HealthCheck != nil {
		printHealthCheck(img.HealthCheck)
	}

	printStrings("Names history", img.NamesHistory)

	fmt.Printf(
		"\nBuild history: %d entries\n",
		len(img.History),
	)

	if showHistory {
		printHistory(img.History)
	}
}

func printConfig(cfg *image.Config, showEnv bool) {
	fmt.Println("\nConfiguration")
	fmt.Printf("  User:        %q\n", cfg.User)
	fmt.Printf("  Working dir: %q\n", cfg.WorkingDir)
	fmt.Printf("  Entrypoint:  %q\n", cfg.Entrypoint)
	fmt.Printf("  Command:     %q\n", cfg.Cmd)
	fmt.Printf("  Stop signal: %q\n", cfg.StopSignal)

	fmt.Printf(
		"  Environment: %d variables\n",
		len(cfg.Env),
	)

	if showEnv {
		printStrings("Environment", cfg.Env)
	}

	printSet("Exposed ports", cfg.ExposedPorts)
	printSet("Volumes", cfg.Volumes)
	printMap("Configuration labels", cfg.Labels)
}

func printHealthCheck(cfg *image.HealthConfig) {
	fmt.Println("\nHealthcheck")
	fmt.Printf("  Test:         %q\n", cfg.Test)
	fmt.Printf("  Interval:     %s\n", time.Duration(cfg.Interval))
	fmt.Printf("  Timeout:      %s\n", time.Duration(cfg.Timeout))
	fmt.Printf("  Start period: %s\n", time.Duration(cfg.StartPeriod))
	fmt.Printf("  Retries:      %d\n", cfg.Retries)
}

func printHistory(history []image.History) {
	for i, entry := range history {
		fmt.Printf("\n  Entry %d\n", i+1)

		if !entry.Created.IsZero() {
			fmt.Printf(
				"    Created:     %s\n",
				entry.Created.Format(time.RFC3339),
			)
		}

		fmt.Printf("    Created by:  %s\n", entry.CreatedBy)
		fmt.Printf("    Author:      %s\n", entry.Author)
		fmt.Printf("    Comment:     %s\n", entry.Comment)
		fmt.Printf("    Empty layer: %t\n", entry.EmptyLayer)
	}
}

func printStrings(title string, values []string) {
	if len(values) == 0 {
		return
	}

	fmt.Printf("\n%s\n", title)

	for _, value := range values {
		fmt.Printf("  %s\n", value)
	}
}

func printMap(title string, values map[string]string) {
	if len(values) == 0 {
		return
	}

	keys := make([]string, 0, len(values))

	for key := range values {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	fmt.Printf("\n%s\n", title)

	for _, key := range keys {
		fmt.Printf("  %s=%s\n", key, values[key])
	}
}

func printSet(title string, values map[string]struct{}) {
	if len(values) == 0 {
		return
	}

	keys := make([]string, 0, len(values))

	for key := range values {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	printStrings(title, keys)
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
