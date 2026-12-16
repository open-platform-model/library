package kernel

import (
	"errors"
	"slices"

	"cuelang.org/go/cue"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/internal/coregraph"
	"github.com/open-platform-model/library/opm/platform"
)

var (
	pathRegistry     = cue.ParsePath("#registry")
	pathEnable       = cue.ParsePath("enable")
	pathEntryVersion = cue.ParsePath("version")
	pathTransformers = cue.ParsePath("#transformers")
)

// registryEntry is what the render reads of one `#registry` entry of the
// platform: its key, its version and the names of its transformers.
type registryEntry struct {
	key     string
	version string
}

// enabledTransformers maps the name of each transformer of an enabled
// `#registry` entry of the platform package to its entry. It reads the
// package value as data and gives nil when the registry cannot be read.
func enabledTransformers(pkg cue.Value) map[string]registryEntry {
	reg := pkg.LookupPath(pathRegistry)
	if !reg.Exists() {
		return nil
	}
	entries, err := reg.Fields()
	if err != nil {
		return nil
	}
	owner := map[string]registryEntry{}
	for entries.Next() {
		entry := entries.Value()
		enabled, err := entry.LookupPath(pathEnable).Bool()
		if err != nil || !enabled {
			continue
		}
		version, err := entry.LookupPath(pathEntryVersion).String()
		if err != nil {
			continue
		}
		txs, err := entry.LookupPath(pathTransformers).Fields()
		if err != nil {
			continue
		}
		e := registryEntry{key: entries.Selector().Unquoted(), version: version}
		for txs.Next() {
			owner[txs.Selector().Unquoted()] = e
		}
	}
	return owner
}

// explainCoreMismatch reworks the per-pair errors of a failed decode. A pair
// that failed the concreteness check, whose transformer an enabled entry of
// the platform's `#registry` lists, and whose entry's module imports a core
// path other than the one core path of the platform module, belongs to a
// [*oerrors.CatalogCoreMismatchError]. The result holds one such error for
// each catalog, at the place of the first failed pair of that catalog and
// holding the transform errors of all its failed pairs; every other error
// keeps its place. When no pair meets the conditions, or the platform package
// carries no load graph, errs is returned as it is.
func explainCoreMismatch(plat *platform.Platform, errs []error) []error {
	marked := make([]*oerrors.TransformError, len(errs))
	found := false
	for i, err := range errs {
		terr, isTransform := err.(*oerrors.TransformError)
		var nc *notConcreteError
		if isTransform && errors.As(terr.Cause, &nc) {
			marked[i] = terr
			found = true
		}
	}
	if !found {
		return errs
	}

	owner := enabledTransformers(plat.Package)
	if len(owner) == 0 {
		return errs
	}
	root, byModule, ok := coregraph.Imports(plat.Package)
	if !ok || len(byModule[root]) != 1 {
		return errs
	}
	platformCore := byModule[root][0]

	byCatalog := map[string]*oerrors.CatalogCoreMismatchError{}
	out := make([]error, 0, len(errs))
	for i, err := range errs {
		terr := marked[i]
		if terr == nil {
			out = append(out, err)
			continue
		}
		entry, listed := owner[terr.Transformer]
		if !listed {
			out = append(out, err)
			continue
		}
		core := byModule[entry.key]
		if !slices.ContainsFunc(core, func(p string) bool { return p != platformCore }) {
			out = append(out, err)
			continue
		}
		mm := byCatalog[entry.key]
		if mm == nil {
			mm = &oerrors.CatalogCoreMismatchError{
				Platform:       platformName(plat),
				PlatformCore:   platformCore,
				Catalog:        entry.key,
				CatalogVersion: entry.version,
				CatalogCore:    slices.Clone(core),
			}
			byCatalog[entry.key] = mm
			out = append(out, mm)
		}
		mm.Failed = append(mm.Failed, terr)
	}
	return out
}
