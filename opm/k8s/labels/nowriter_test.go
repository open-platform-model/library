package labels_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestNoLibraryCodeSetsTheAdoptAnnotation keeps the library from writing the
// adopt annotation. Outside this package, which declares the key, and
// opm/k8s/ownership, which only reads it, no non-test file under opm/ spells
// its literal or refers to [labels.AnnotationAdopt]. Only a user writes the
// annotation (enhancement 0012).
func TestNoLibraryCodeSetsTheAdoptAnnotation(t *testing.T) {
	requireNoMention(t, "opmodel.dev/adopt", "AnnotationAdopt", filepath.Join("k8s", "ownership"))
}

// TestNoLibraryCodeSetsANamespaceMark keeps the library from writing the two
// marks of a Namespace. Outside this package, which declares and reads them,
// no non-test file under opm/ spells one of the literals or refers to one of
// the constants. Only a user writes the marks.
func TestNoLibraryCodeSetsANamespaceMark(t *testing.T) {
	t.Run("suspend", func(t *testing.T) {
		requireNoMention(t, "opmodel.dev/suspend", "AnnotationSuspend")
	})
	t.Run("prune", func(t *testing.T) {
		requireNoMention(t, "opmodel.dev/prune", "AnnotationPrune")
	})
}

// requireNoMention fails when a non-test Go file under opm/, outside this
// package, spells the annotation key in a string literal or refers to the
// constant that declares it. The folders in readers, relative to opm/, may
// refer to the constant but not spell the key.
func requireNoMention(t *testing.T, key, constant string, readers ...string) {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	require.NoError(t, err)
	self, err := filepath.Abs(".")
	require.NoError(t, err)
	for i, reader := range readers {
		readers[i] = filepath.Join(root, reader)
	}

	var offences []string
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		dir := filepath.Dir(path)
		if dir == self {
			return nil
		}
		fset := token.NewFileSet()
		f, perr := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if perr != nil {
			return perr
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BasicLit:
				if n.Kind != token.STRING {
					return true
				}
				if v, uerr := strconv.Unquote(n.Value); uerr == nil && strings.Contains(v, key) {
					offences = append(offences, fset.Position(n.Pos()).String()+": spells "+key)
				}
			case *ast.SelectorExpr:
				if n.Sel.Name == constant && !slices.Contains(readers, dir) {
					offences = append(offences, fset.Position(n.Pos()).String()+": refers to labels."+constant)
				}
			}
			return true
		})
		return nil
	})
	require.NoError(t, err)
	require.Empty(t, offences)
}
