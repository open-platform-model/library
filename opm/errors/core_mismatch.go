package errors

import (
	"fmt"
	"strings"
)

// CatalogCoreMismatchError reports that a failed render has a catalog on
// another core major than its platform. Kernel.Render puts one in the cause of
// its RenderError for each enabled catalog of the platform that has a matched
// pair whose output failed the concreteness check, when the catalog module
// imports a core path that the platform module does not. It stands in place of
// the transform errors of those pairs, which it holds in Failed. The kernel
// never returns it for a render that works, for an output that carries a CUE
// error, or for a platform value that carries no load graph.
//
// A catalog on another core major than its platform can give an output that is
// not concrete. The kernel cannot tell that cause from a value that the module
// left out, so the message says that the pairing can give such an output, and
// each pair keeps its own cause.
type CatalogCoreMismatchError struct {
	// Platform is the name of the platform.
	Platform string

	// PlatformCore is the core path that the platform module imports, with its
	// major, for example "opmodel.dev/core@v1".
	PlatformCore string

	// Catalog is the registry key of the catalog: its major-qualified module
	// path, for example "opmodel.dev/catalogs/opm@v4".
	Catalog string

	// CatalogVersion is the version of the registry entry, for example
	// "4.8.0".
	CatalogVersion string

	// CatalogCore holds the sorted core paths that the catalog module
	// imports, for example "opmodel.dev/core@v2".
	CatalogCore []string

	// Failed holds the transform errors of the failed pairs of the catalog, in
	// pair order.
	Failed []*TransformError
}

// Error returns a first line that names the platform, its core path, the
// catalog, its version and each core path of the catalog, says that such a
// pairing can give an output that is not concrete, and names the action. One
// line for each held transform error follows.
func (e *CatalogCoreMismatchError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "platform %q is built on %s and its catalog %s %s on %s: a catalog on another core major than its platform can give an output that is not concrete; use a release of the catalog that is built on %s",
		e.Platform, e.PlatformCore, e.Catalog, e.CatalogVersion, strings.Join(e.CatalogCore, ", "), e.PlatformCore)
	for _, f := range e.Failed {
		b.WriteString("\n")
		b.WriteString(f.Error())
	}
	return b.String()
}

// Unwrap returns the held transform errors, in the order of Failed, so that
// errors.As reaches each of them.
func (e *CatalogCoreMismatchError) Unwrap() []error {
	out := make([]error, len(e.Failed))
	for i, f := range e.Failed {
		out[i] = f
	}
	return out
}
