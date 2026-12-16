// Command loveforge starts the editor or runs a CLI command.
package main

import (
	"os"

	"github.com/loveforge/loveforge/internal/cli"
	"github.com/loveforge/loveforge/internal/ui"
)

func main() {
	cli.SetEditor(ui.Run)
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
