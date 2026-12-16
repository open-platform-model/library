// Package coregraph reads the core imports of a built package value from the
// load graph the value carries.
package coregraph

import "cuelang.org/go/cue"

// Imports reads the load graph that a built package value carries. root is
// the module path of the package's own module. byModule maps each module of
// the graph that imports opmodel.dev/core to the sorted core import paths of
// its packages ("opmodel.dev/core@v1"). ok is false when v carries no load
// graph.
func Imports(v cue.Value) (root string, byModule map[string][]string, ok bool) {
	panic("not implemented")
}
