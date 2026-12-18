package errors_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// exportedNames parses the non-test Go files of opm/errors and returns the
// names of its exported package-level types, functions, variables and
// constants.
func exportedNames(t *testing.T) map[string]bool {
	t.Helper()
	entries, err := os.ReadDir(".")
	require.NoError(t, err)
	names := map[string]bool{}
	fset := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
		require.NoError(t, err)
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name.IsExported() {
					names[d.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name.IsExported() {
							names[s.Name.Name] = true
						}
					case *ast.ValueSpec:
						for _, n := range s.Names {
							if n.IsExported() {
								names[n.Name] = true
							}
						}
					}
				}
			}
		}
	}
	require.NotEmpty(t, names, "found no exported identifier in opm/errors; the scan is broken")
	return names
}

// TestErrors_DeclaresNoRetiredName pins the absence of every retired error
// name: the validation projections and the render's old core major
// explanation.
func TestErrors_DeclaresNoRetiredName(t *testing.T) {
	// Scenario: opm/errors carries no validation projections
	// Fails when: opm/errors still exports CatalogCoreMismatchError, or a
	// retired validation projection type comes back.
	names := exportedNames(t)
	for _, retired := range []string{
		"ConfigError",
		"ValidationError",
		"FieldError",
		"ErrorLocation",
		"GroupedError",
		"MultiSourceError",
		"LayerError",
		"DetailedError",
		"CatalogCoreMismatchError",
	} {
		assert.False(t, names[retired], "opm/errors must not export %s", retired)
	}
}

// TestErrors_DeclaresTheNamedErrorTypes is a guard: the error types that the
// scenario names stay exported, so the absence check above reads a package
// that holds them.
func TestErrors_DeclaresTheNamedErrorTypes(t *testing.T) {
	// Scenario: opm/errors carries no validation projections
	// Fails when: a named error type of the scenario (the identity error,
	// the transform error, the two core major causes with the entry type, or
	// the one validation marker) is no longer exported from opm/errors.
	names := exportedNames(t)
	for _, named := range []string{
		"IdentityError",
		"TransformError",
		"CoreMajorMismatchError",
		"CoreMajorModule",
		"ModuleCoreMissingError",
		"ConfigValidationError",
	} {
		assert.True(t, names[named], "opm/errors must export %s", named)
	}
}
