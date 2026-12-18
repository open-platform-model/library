// Package coregraph reads the core modules of a package from its load graph:
// the graph a built package value carries, or the graph of a loaded package
// instance, also one whose build failed.
//
// It evaluates nothing and loads nothing: the graph is the one the loader
// already built, reached through [cue.Value.BuildInstance] or given as the
// loaded [build.Instance]. The read takes the
// module that each import resolved to and parses no import string, so every
// spelling of a core import gives the same answer.
package coregraph

import (
	"sort"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/build"
)

// corePath is the module path of core, without its major.
const corePath = "opmodel.dev/core"

// isCore reports whether module is a core module with a major
// ("opmodel.dev/core@v1"): the module path is exactly the core path, so a
// module whose path only starts with the same letters is not core.
func isCore(module string) bool {
	path, major, found := strings.Cut(module, "@")
	return found && major != "" && path == corePath
}

// InstanceImports reads the load graph of a loaded package instance, as
// [Imports] reads it from a built value, also when the build of the instance
// failed. ok is false when bi carries no load graph.
func InstanceImports(bi *build.Instance) (root string, byModule map[string][]string, ok bool) {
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
		for _, dep := range i.Imports {
			if dep != nil && isCore(dep.Module) {
				if found[i.Module] == nil {
					found[i.Module] = map[string]bool{}
				}
				found[i.Module][dep.Module] = true
			}
			walk(dep)
		}
	}
	walk(bi)

	byModule = make(map[string][]string, len(found))
	for mod, cores := range found {
		sorted := make([]string, 0, len(cores))
		for c := range cores {
			sorted = append(sorted, c)
		}
		sort.Strings(sorted)
		byModule[mod] = sorted
	}
	return bi.Module, byModule, true
}

// Imports reads the load graph that a built package value carries. root is
// the module path of the package's own module. byModule maps each module of
// the graph that imports a package of opmodel.dev/core to the sorted core
// modules it imports ("opmodel.dev/core@v1"), each as the loader resolved it,
// whatever way the import is spelled. ok is false when v carries no load
// graph.
func Imports(v cue.Value) (root string, byModule map[string][]string, ok bool) {
	return InstanceImports(v.BuildInstance())
}
