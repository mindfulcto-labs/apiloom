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
		fmt.Printf("fgctl %s (commit: %s, built: %s)\n", version, commit, date)
		os.Exit(0)
	}

	// TODO: Initialize CLI with Cobra
	fmt.Println("fgctl - FlexGateway CLI")
}
