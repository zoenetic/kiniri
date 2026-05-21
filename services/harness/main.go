package main

import (
	"fmt"
	"os"

	"github.com/zoenetic/harness/internal/cli"
)

func main() {
	if err := cli.Root().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "harness:", err)
		os.Exit(1)
	}
}
