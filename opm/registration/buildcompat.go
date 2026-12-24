package registration

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/mod/modfile"

	"github.com/open-platform-model/library/opm/catalog"
	"github.com/open-platform-model/library/opm/internal/modversion"
	"github.com/open-platform-model/library/opm/internal/renderstage"
)

// PlatformRequirements reads the dependency versions committed in the module
// file of the platform module in dir, keyed by major-qualified path as
// [catalog.Catalog.Requires] keys its own answer. A platform's subscriptions
// say what was asked for; this file says what it resolved to, which is what a
// provider's transformers build against.
func PlatformRequirements(dir string) (map[string]string, error) {
	path := filepath.Join(dir, filepath.FromSlash(renderstage.ModFileName))
	data, err := os.ReadFile(path) //nolint:gosec // dir is the caller's own platform module directory
	if err != nil {
		return nil, fmt.Errorf("reading generated platform %s: %w", renderstage.ModFileName, err)
	}
	f, err := modfile.Parse(data, path)
	if err != nil {
		return nil, fmt.Errorf("parsing generated platform %s: %w", renderstage.ModFileName, err)
	}

	reqs := make(map[string]string, len(f.Deps))
	for depPath, dep := range f.Deps {
		if dep == nil {
			continue
		}
		reqs[depPath] = dep.Version
	}
	return reqs, nil
}

// opmNamespacePrefixes are the module-path prefixes the build comparison
// covers. A catalog's third-party dependencies are not the platform's
// business: only a path both sides can share makes a provider incompatible.
var opmNamespacePrefixes = []string{"opmodel.dev/", "testing.opmodel.dev/"}

// buildIncompatibility compares the catalog's committed requirements with the
// platform's resolved versions and returns the refusal message for the first
// incompatible shared path in path order, or the empty string.
//
// Two majors of one module are two paths, and a platform can carry several. A
// requirement is compared with the platform's version of the same major: newer
// is refused, at or below is accepted, because a provider tidied against an
// older build runs against a newer platform. It is refused as a major
// mismatch, without comparing versions, only when the platform holds the
// module at other majors alone. The error is a version that cannot be
// compared.
//
// Refusing here, not at render, names the provider that is incompatible
// instead of whichever instance happens to render first.
func buildIncompatibility(cat *catalog.Catalog, platformReqs map[string]string) (string, error) {
	catalogReqs, err := cat.Requires()
	if err != nil {
		return fmt.Sprintf("Claimed catalog's committed requirements could not be read: %v", err), nil
	}

	// The platform's paths grouped by base path, sorted, to tell a major
	// mismatch from a module the platform does not carry.
	majorsByBase := make(map[string][]string, len(platformReqs))
	for _, qualified := range slices.Sorted(maps.Keys(platformReqs)) {
		if base, _, ok := ast.SplitPackageVersion(qualified); ok {
			majorsByBase[base] = append(majorsByBase[base], qualified)
		}
	}

	for _, qualified := range slices.Sorted(maps.Keys(catalogReqs)) {
		base, _, ok := ast.SplitPackageVersion(qualified)
		if !ok || !inOPMNamespace(qualified) {
			continue
		}
		catalogVersion := catalogReqs[qualified]

		if platformVersion, same := platformReqs[qualified]; same {
			// A path a local replacement serves carries no version: nothing
			// to compare, and nothing to refuse it on.
			if catalogVersion == "" || platformVersion == "" {
				continue
			}
			order, err := modversion.Compare(catalogVersion, platformVersion)
			if err != nil {
				return "", fmt.Errorf("comparing the versions of %s: %w", qualified, err)
			}
			if order > 0 {
				return conservativeRefusal(base, qualified, catalogVersion, platformVersion,
					"a provider cannot require a newer build than the platform it runs in"), nil
			}
			continue
		}

		if resolved := majorsByBase[base]; len(resolved) > 0 {
			return conservativeRefusal(base, qualified, catalogVersion, resolvedMajors(resolved, platformReqs),
				"majors are not comparable, so the requirement is refused without comparing versions"), nil
		}
	}

	return "", nil
}

// resolvedMajors names each path with the version it resolved to, or the path
// alone when it carries none.
func resolvedMajors(qualified []string, platformReqs map[string]string) string {
	named := make([]string, 0, len(qualified))
	for _, path := range qualified {
		if version := platformReqs[path]; version != "" {
			path += " at " + version
		}
		named = append(named, path)
	}
	return strings.Join(named, ", ")
}

// conservativeRefusal words a build refusal: the path and both versions, that
// the comparison is conservative, and what the author does about it.
func conservativeRefusal(base, qualified, catalogVersion, platformVersion, why string) string {
	return fmt.Sprintf(
		"Claimed catalog requires %s at %q but the platform resolved %q: %s. "+
			"The comparison is conservative: a cue.mod requirement records what the provider was tidied "+
			"against, not what it uses, so lowering the requirement on %s is the author's fix.",
		qualified, catalogVersion, platformVersion, why, base)
}

// inOPMNamespace reports whether a platform and a provider catalog can share
// the module path.
func inOPMNamespace(path string) bool {
	return slices.ContainsFunc(opmNamespacePrefixes, func(prefix string) bool {
		return strings.HasPrefix(path, prefix)
	})
}
