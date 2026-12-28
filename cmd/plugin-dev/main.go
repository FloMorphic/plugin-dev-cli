package main

import (
	"os"

	"github.com/Inflowenger/plugin-dev-cli/internal/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
