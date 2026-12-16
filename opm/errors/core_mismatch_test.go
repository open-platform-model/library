package errors_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
)

// firstLine returns the text of s before its first newline.
func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}

// TestCatalogCoreMismatchError_MessageNamesTheFactsAndTheAction pins the
// scenario "The message names the facts and the action": the first line holds
// the platform, its core path, the catalog, its version and the core path of
// the catalog, and says to use a release of the catalog that is built on the
// core path of the platform.
func TestCatalogCoreMismatchError_MessageNamesTheFactsAndTheAction(t *testing.T) {
	err := &oerrors.CatalogCoreMismatchError{
		Platform:       "p",
		PlatformCore:   "opmodel.dev/core@v1",
		Catalog:        "opmodel.dev/catalogs/opm@v4",
		CatalogVersion: "4.8.0",
		CatalogCore:    []string{"opmodel.dev/core@v2"},
	}

	first := firstLine(err.Error())

	for _, fact := range []string{
		"p",
		"opmodel.dev/core@v1",
		"opmodel.dev/catalogs/opm@v4",
		"4.8.0",
		"opmodel.dev/core@v2",
	} {
		assert.Contains(t, first, fact, "the first line names %q", fact)
	}
	assert.Contains(t, first, "use a release of the catalog that is built on opmodel.dev/core@v1",
		"the first line names the one action")
	assert.Contains(t, first, "can give an output that is not concrete",
		"the first line says what a catalog on another core major can give")
}

// TestCatalogCoreMismatchError_PairErrorsAreReachable pins the scenario "The
// pair errors are reachable through the error": a mismatch error that holds
// two transform errors returns both from Unwrap in the order of Failed, and
// its message holds one line for each after the first line.
func TestCatalogCoreMismatchError_PairErrorsAreReachable(t *testing.T) {
	first := &oerrors.TransformError{Component: "web", Transformer: "tx/deployment@4.8.0", Cause: errors.New("output is not concrete: a")}
	second := &oerrors.TransformError{Component: "db", Transformer: "tx/statefulset@4.8.0", Cause: errors.New("output is not concrete: b")}
	err := &oerrors.CatalogCoreMismatchError{
		Platform:       "p",
		PlatformCore:   "opmodel.dev/core@v1",
		Catalog:        "opmodel.dev/catalogs/opm@v4",
		CatalogVersion: "4.8.0",
		CatalogCore:    []string{"opmodel.dev/core@v2"},
		Failed:         []*oerrors.TransformError{first, second},
	}

	unwrapped := err.Unwrap()

	require.Len(t, unwrapped, 2)
	assert.Same(t, first, unwrapped[0], "Unwrap returns the held errors in the order of Failed")
	assert.Same(t, second, unwrapped[1])

	lines := strings.Split(err.Error(), "\n")
	require.Len(t, lines, 3, "the first line, then one line for each held transform error")
	assert.Equal(t, first.Error(), lines[1])
	assert.Equal(t, second.Error(), lines[2])

	var got *oerrors.TransformError
	require.ErrorAs(t, err, &got, "errors.As reaches a held transform error through Unwrap")
	assert.Same(t, first, got, "the first held error is found first")
}

// TestCatalogCoreMismatchError_TwoCorePathsAreBothListed pins the scenario "A
// catalog that imports two core paths lists both": the first line names both
// core paths of the catalog.
func TestCatalogCoreMismatchError_TwoCorePathsAreBothListed(t *testing.T) {
	// The platform stands on a third core path, so that each of the two paths
	// of the catalog can only come from the list of the catalog.
	err := &oerrors.CatalogCoreMismatchError{
		Platform:       "p",
		PlatformCore:   "opmodel.dev/core@v3",
		Catalog:        "opmodel.dev/catalogs/opm@v4",
		CatalogVersion: "4.8.0",
		CatalogCore:    []string{"opmodel.dev/core@v1", "opmodel.dev/core@v2"},
	}

	first := firstLine(err.Error())

	assert.Contains(t, first, "opmodel.dev/core@v1")
	assert.Contains(t, first, "opmodel.dev/core@v2", "the second core path of the catalog is named")
}
