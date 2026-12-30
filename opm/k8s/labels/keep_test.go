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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/k8s/labels"
)

// keepKey is the keep annotation as it stands in modules and on objects in
// clusters. The tests spell it out, so a changed constant cannot take them
// along.
const keepKey = "opmodel.dev/keep"

func TestKeepAnnotationKey(t *testing.T) {
	assert.Equal(t, keepKey, labels.AnnotationKeep)
}

// TestDocNamesTheKeepAnnotation checks that the package documentation names
// the annotation, since a reader has to learn there who writes it.
func TestDocNamesTheKeepAnnotation(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "doc.go", nil, parser.ParseComments)
	require.NoError(t, err)
	assert.Contains(t, f.Doc.Text(), "[AnnotationKeep]")
}

// TestNoLibraryCodeSetsTheKeepAnnotation keeps the library from writing the
// keep annotation. No non-test file under opm/ spells its key outside this
// package, and none refers to [labels.AnnotationKeep] outside this package,
// opm/k8s/ownership and opm/k8s/fieldowner, which only read it.
func TestNoLibraryCodeSetsTheKeepAnnotation(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	require.NoError(t, err)
	self := filepath.Join(root, "k8s", "labels")
	readers := []string{filepath.Join(root, "k8s", "ownership"), filepath.Join(root, "k8s", "fieldowner")}

	var offences []string
	files := 0
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (path == self || d.Name() == "testdata") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		files++
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BasicLit:
				if v, uerr := strconv.Unquote(n.Value); n.Kind == token.STRING && uerr == nil && strings.Contains(v, keepKey) {
					offences = append(offences, fset.Position(n.Pos()).String()+": spells the keep annotation key")
				}
			case *ast.SelectorExpr:
				if !slices.Contains(readers, filepath.Dir(path)) && n.Sel.Name == "AnnotationKeep" {
					offences = append(offences, fset.Position(n.Pos()).String()+": refers to labels.AnnotationKeep")
				}
			}
			return true
		})
		return nil
	})
	require.NoError(t, err)
	require.NotZero(t, files, "the walk read the library")
	assert.Empty(t, offences)
}
