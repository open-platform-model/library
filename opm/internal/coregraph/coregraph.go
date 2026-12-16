// Package coregraph reads the core imports of a built package value from the
// load graph the value carries.
//
// It evaluates nothing and loads nothing: the graph is the one the loader
// already built, reached through [cue.Value.BuildInstance].
package coregraph

import (
	"sort"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/build"
)

// corePrefix starts every import path of the core module with its major
// ("opmodel.dev/core@v1").
const corePrefix = "opmodel.dev/core@"

// Imports reads the load graph that a built package value carries. root is
// the module path of the package's own module. byModule maps each module of
// the graph that imports opmodel.dev/core to the sorted core import paths of
// its packages ("opmodel.dev/core@v1"). ok is false when v carries no load
// graph.
func Imports(v cue.Value) (root string, byModule map[string][]string, ok bool) {
	bi := v.BuildInstance()
	// A value compiled from a string has an instance with no module and no
	// imports: it records no load graph, so it has no answer.
	if bi == nil || bi.Module == "" {
		return "", nil, false
	}

	found := map[string]map[string]bool{}
	seen := map[*build.Instance]bool{}
	var walk func(i *build.Instance)
	walk = func(i *build.Instance) {
		if i == nil || seen[i] {
			return
		}
		seen[i] = true
		for _, ip := range i.ImportPaths {
			if strings.HasPrefix(ip, corePrefix) {
				if found[i.Module] == nil {
					found[i.Module] = map[string]bool{}
				}
				found[i.Module][ip] = true
			}
		}
		for _, dep := range i.Imports {
			walk(dep)
		}
	}
	walk(bi)

	byModule = make(map[string][]string, len(found))
	for mod, paths := range found {
		sorted := make([]string, 0, len(paths))
		for p := range paths {
			sorted = append(sorted, p)
		}
		sort.Strings(sorted)
		byModule[mod] = sorted
	}
	return bi.Module, byModule, true
}
