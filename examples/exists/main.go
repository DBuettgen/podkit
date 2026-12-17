package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/dbuettgen/podkit"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if len(os.Args) != 2 {
		return fmt.Errorf(
			"usage: exists <container>",
		)
	}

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

	id := os.Args[1]

	exists, err := cli.Containers().Exists(ctx, id)
	if err != nil {
		return err
	}

	fmt.Printf("Host: %s\n", cli.Host())
	fmt.Printf("API version: %s\n", cli.ClientVersion())
	fmt.Printf("Container: %s\n", id)
	fmt.Printf("Exists: %t\n", exists)

	return nil
}
