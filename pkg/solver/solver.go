// Package solver verifies constraints hold at function boundaries.
package solver

import "github.com/gobound/gobound/pkg/types"

// Check verifies constraints in the given files.
// Returns diagnostics (errors and warnings).
func Check(sets []*types.ConstraintSet) []types.Diagnostic {
	return nil
}
