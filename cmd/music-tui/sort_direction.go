package main

import "slices"

// sortDesc is set from the --sort-desc flag once per CLI invocation. The CLI
// runs single-threaded, so the helpers below read it directly instead of
// threading a boolean through every list mode.
var sortDesc bool

// reverseIfSortDesc flips a sorted slice when --sort-desc is active.  For
// stable sorts this yields the reverse comparison with tied items reversed too.
func reverseIfSortDesc[T any](s []T) {
	if sortDesc && len(s) > 1 {
		slices.Reverse(s)
	}
}
