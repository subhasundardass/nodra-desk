package main

import (
	"os"

	"github.com/incurl/nodra-desk/internal/cli"
)

func main() {
	if err := cli.NewRootCommand().Execute(); err != nil {
		os.Exit(1)
	}
}
