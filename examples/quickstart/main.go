package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/dbuettgen/podkit/client"
)

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	cli, err := client.New(
		client.FromEnv,
		client.WithAPIVersionNegotiation(),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer cli.Close()

	ping, err := cli.Ping(ctx)
	if err != nil {
		log.Fatal(err)
	}

	if err := cli.NegotiateAPIVersion(ctx); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Connected to Podman")
	fmt.Println("Host:", cli.Host())
	fmt.Println("API version:", ping.LibpodAPIVersion)
	fmt.Println("Client version:", cli.ClientVersion())
}
