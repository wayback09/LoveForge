// Command loveforge-cli is the headless build of LoveForge: it runs the
// CLI commands without the editor UI (and without any GUI dependencies).
package main

import (
	"os"

	"github.com/loveforge/loveforge/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
