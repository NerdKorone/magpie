package main

import (
	"os"

	"github.com/NerdKorone/magpie/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr, os.Stdin))
}
