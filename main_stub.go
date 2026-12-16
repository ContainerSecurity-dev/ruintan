//go:build !wails

// See ADR-002.

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "ruintan: built without the wails build tag; run `wails build` or `wails dev` (see docs/plan.md)")
	os.Exit(1)
}
