package object_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// goFiles returns the paths of the Go files under root whose names pass keep.
func goFiles(t *testing.T, root string, keep func(name string) bool) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(path, ".go") && keep(d.Name()) {
			out = append(out, path)
		}
		return nil
	})
	require.NoError(t, err)
	require.NotEmpty(t, out, "no Go file under %s", root)
	return out
}

// The done-when line of the change: no non-test file under opm/k8s imports
// the CUE SDK. The tier reads a rendered object as JSON and holds no CUE
// value. (Test files are outside this rule.)
func TestTier_NonTestFilesImportNoCUESDK(t *testing.T) {
	fset := token.NewFileSet()
	for _, path := range goFiles(t, "..", func(name string) bool { return !strings.HasSuffix(name, "_test.go") }) {
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		require.NoError(t, err)
		for _, imp := range f.Imports {
			assert.Falsef(t, strings.HasPrefix(strings.Trim(imp.Path.Value, `"`), "cuelang.org/go"),
				"%s imports the CUE SDK: %s", path, imp.Path.Value)
		}
	}
}

// The done-when line of the change: no file under opm names object.Resource,
// and none declares a Resource type or its constructors in the tier. The
// field Compiled.Value is covered by the field-set test of Compiled in
// opm/kernel and by the compiler: a use of the removed field does not build.
func TestOpm_NamesNoObjectResource(t *testing.T) {
	fset := token.NewFileSet()
	for _, path := range goFiles(t, "../..", func(string) bool { return true }) {
		f, err := parser.ParseFile(fset, path, nil, 0)
		require.NoError(t, err)

		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SelectorExpr:
				if pkg, ok := x.X.(*ast.Ident); ok && pkg.Name == "object" {
					switch x.Sel.Name {
					case "Resource", "NewResource", "Resources":
						t.Errorf("%s: names object.%s", fset.Position(x.Pos()), x.Sel.Name)
					}
				}
			case *ast.TypeSpec:
				if x.Name.Name == "Resource" && f.Name.Name == "object" {
					t.Errorf("%s: declares the type Resource in package object", fset.Position(x.Pos()))
				}
			case *ast.FuncDecl:
				if x.Recv == nil && f.Name.Name == "object" && (x.Name.Name == "NewResource" || x.Name.Name == "Resources") {
					t.Errorf("%s: declares %s in package object", fset.Position(x.Pos()), x.Name.Name)
				}
			}
			return true
		})
	}
}

// Scenario "One compiled-output type": Compiled is declared in opm/kernel
// only, and no opm/core package exists.
func TestOpm_CompiledIsDeclaredInTheKernelOnly(t *testing.T) {
	fset := token.NewFileSet()
	var declaredIn []string
	for _, path := range goFiles(t, "../..", func(name string) bool { return !strings.HasSuffix(name, "_test.go") }) {
		f, err := parser.ParseFile(fset, path, nil, 0)
		require.NoError(t, err)
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, s := range gd.Specs {
				if ts := s.(*ast.TypeSpec); ts.Name.Name == "Compiled" {
					declaredIn = append(declaredIn, filepath.ToSlash(filepath.Dir(path)))
				}
			}
		}
	}
	assert.Equal(t, []string{"../../kernel"}, declaredIn, "Compiled is declared in opm/kernel only")

	_, err := os.Stat("../../core")
	assert.ErrorIs(t, err, fs.ErrNotExist, "no opm/core package exists")
}
