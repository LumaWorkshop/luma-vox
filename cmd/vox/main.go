// Command vox orchestrates the voice tools already installed on a machine.
//
// It is a control plane, not a speech system. It decides which voice system owns
// command interpretation and moves between them deterministically.
package main

import (
	"os"

	"github.com/lumaworkshop/luma-vox/internal/cli"
	"github.com/lumaworkshop/luma-vox/internal/version"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr, version.Number))
}
