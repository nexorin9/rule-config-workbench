package main

import (
	"log"
	"os"

	"rule-config-workbench/cli"
)

func main() {
	if err := cli.Run(os.Args); err != nil {
		log.Fatalf("rcw error: %v", err)
	}
}