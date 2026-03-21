package main

import (
	"fmt"
	"os"
)

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Printf("flexcontrolplane %s (commit: %s, built: %s)\n", version, commit, date)
		os.Exit(0)
	}

	// TODO: Initialize control plane
	fmt.Println("FlexGateway control plane starting...")
}
