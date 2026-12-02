// Command arttiers builds the lower-resolution tiers of the art drawn for 3840 × 2160, which go tool game assets then packs into atlases as it packs the 4K sources: each tier holds every source PNG scaled down by its factor.
//
// Run it from the repository root after changing art: go run ./tools/arttiers.
package main

import (
	"fmt"
	"os"
)

func main() {
	if err := build("."); err != nil {
		fmt.Fprintln(os.Stderr, "arttiers:", err)
		os.Exit(1)
	}
}
