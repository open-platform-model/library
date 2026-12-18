package coregraph_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/helper/platformmodule"
	"github.com/open-platform-model/library/opm/internal/coregraph"
	"github.com/open-platform-model/library/opm/internal/loader"
	"github.com/open-platform-model/library/opm/internal/registrytest"
	"github.com/open-platform-model/library/opm/internal/schematest"
	"github.com/open-platform-model/library/opm/module"
)

const (
	fixturePrefix = "testing.opmodel.dev/library-render"
	fixtureCat    = fixturePrefix + "/cat@v0"

	// The fixture catalog's published build on core 1, and the version under
	// which the test registry serves its copy on core 2.
	catOnCore1 = "0.1.0"
	catOnCore2 = "0.3.0"
)

// platformPackage writes a platform module that registers the fixture
// catalog at version, with the kernel's own generator and closure, into a
// folder of the test, and returns the package value the kernel's loader
// builds from it, shape gate included. The in-process registry serves the
// committed fixture tree and a copy of its catalog on core 2 under
// catOnCore2. The read is checked on the loaded value, before the core major
// refusal of Kernel.AcquirePlatformFromDir, which refuses that copy.
func platformPackage(t *testing.T, name, version string) (value cue.Value, modulePath string) {
	t.Helper()
	dir := filepath.Join(schematest.LibraryRoot(t), "testdata", "render", "registry")
	mapping := registrytest.NewRegistryFromDirWithCoreTwoCopy(t, dir, fixturePrefix,
		registrytest.Coordinate{Path: fixturePrefix + "/cat", Version: catOnCore1},
		registrytest.Coordinate{Path: fixturePrefix + "/cat", Version: catOnCore2},
	)
	ctx := context.Background()

	src, err := platformmodule.NewRegistry(platformmodule.RegistryConfig{Registry: mapping})
	require.NoError(t, err)
	entries := []platformmodule.Entry{{Path: fixtureCat, Version: version, Enable: true}}
	deps, err := platformmodule.Closure(ctx, src, platformmodule.Roots(entries))
	require.NoError(t, err)
	modulePath = "opmodel.dev/platforms/" + name + "@v0"
	files, err := platformmodule.Generate(platformmodule.Input{
		Name: name, Type: "kubernetes", ModulePath: modulePath, Entries: entries, Deps: deps,
	})
	require.NoError(t, err)
	platDir := filepath.Join(t.TempDir(), "platform")
	require.NoError(t, files.WriteTo(platDir))

	value, err = loader.LoadDir(cuecontext.New(), &module.Source{Root: platDir}, loader.Options{}, loader.PlatformSpec)
	require.NoError(t, err, "the kernel's loader builds the platform package")
	return value, modulePath
}

// failer is the part of testing.TB that requireLoadGraph uses, so the message
// it builds can be checked.
type failer interface {
	Helper()
	Fatalf(format string, args ...any)
}

var (
	rootForm = regexp.MustCompile(`^[^@\s]+@v\d+$`)
	coreForm = regexp.MustCompile(`^opmodel\.dev/core@v\d+$`)
)

// requireLoadGraph fails when the read of a loaded platform package gives no
// answer, a module path with no major, or a resolved core module path in
// another form than opmodel.dev/core@vN. Its message names cueRelease, the
// cuelang.org/go release the caller read with [schematest.CueRelease], and the
// core major refusal of Kernel.AcquirePlatformFromDir that depends on the
// read.
func requireLoadGraph(tb failer, cueRelease, root string, byModule map[string][]string, ok bool) {
	tb.Helper()
	problem := ""
	switch {
	case !ok:
		problem = "the value of a loaded platform package carries no load graph"
	case !rootForm.MatchString(root):
		problem = fmt.Sprintf("the module path %q is not in the form path@vN", root)
	default:
		for mod, paths := range byModule {
			for _, p := range paths {
				if !coreForm.MatchString(p) {
					problem = fmt.Sprintf("module %q names the resolved core module %q, not in the form opmodel.dev/core@vN", mod, p)
				}
			}
		}
	}
	if problem != "" {
		tb.Fatalf("cuelang.org/go %s changed the load graph: %s.\n"+
			"The core major refusal of Kernel.AcquirePlatformFromDir depends on this read; weigh that refusal again before adopting this CUE release.",
			cueRelease, problem)
	}
}

type recorder struct{ msg string }

func (r *recorder) Helper()                           {}
func (r *recorder) Fatalf(format string, args ...any) { r.msg = fmt.Sprintf(format, args...) }

// TestImports_PlatformAndCatalogOnOneCoreMajor pins the scenario "A platform
// and a catalog on one core major": a platform module and a catalog module
// that both import core 1 give exactly opmodel.dev/core@v1 each.
func TestImports_PlatformAndCatalogOnOneCoreMajor(t *testing.T) {
	pkg, modulePath := platformPackage(t, "right", catOnCore1)

	root, byModule, ok := coregraph.Imports(pkg)

	requireLoadGraph(t, schematest.CueRelease(t), root, byModule, ok)
	assert.Equal(t, modulePath, root, "the root is the module path of the platform module")
	assert.Equal(t, []string{"opmodel.dev/core@v1"}, byModule[modulePath], "the platform module imports core 1")
	assert.Equal(t, []string{"opmodel.dev/core@v1"}, byModule[fixtureCat], "the catalog module imports core 1, under its path with its major")
}

// TestImports_CatalogOnAnotherCoreMajor pins the scenario "A catalog on
// another core major": the module of a catalog copy on core 2 gives
// opmodel.dev/core@v2 while the platform module gives opmodel.dev/core@v1.
func TestImports_CatalogOnAnotherCoreMajor(t *testing.T) {
	pkg, modulePath := platformPackage(t, "wrong", catOnCore2)

	root, byModule, ok := coregraph.Imports(pkg)

	requireLoadGraph(t, schematest.CueRelease(t), root, byModule, ok)
	assert.Equal(t, modulePath, root, "the root is the module path of the platform module")
	assert.Equal(t, []string{"opmodel.dev/core@v1"}, byModule[modulePath], "the platform module imports core 1")
	assert.Equal(t, []string{"opmodel.dev/core@v2"}, byModule[fixtureCat], "the catalog module imports core 2")
}

// TestImports_ValueWithNoLoadGraphHasNoAnswer pins the scenario "A value with
// no load graph gives no answer": a value compiled from a string says it has
// no answer. The function returns no error by its signature.
func TestImports_ValueWithNoLoadGraphHasNoAnswer(t *testing.T) {
	v := cuecontext.New().CompileString(`import "strings", x: strings.ToUpper("a")`)
	require.NoError(t, v.Err(), "the test value compiles")

	root, byModule, ok := coregraph.Imports(v)

	assert.False(t, ok, "a value compiled from a string has no answer")
	assert.Empty(t, root)
	assert.Empty(t, byModule)
}

// TestRequireLoadGraph_MessageNamesTheCueReleaseAndTheAcquireRefusal checks
// the check that the two tests above run: it fails when a loaded package
// gives no load graph, or a resolved core module path in another form, and
// its message names the running cuelang.org/go version and the core major
// refusal of Kernel.AcquirePlatformFromDir that depends on the read.
func TestRequireLoadGraph_MessageNamesTheCueReleaseAndTheAcquireRefusal(t *testing.T) {
	// Scenario: A CUE release that changes the load graph is noticed
	// Fails when: the check passes on a load graph that is missing or in another form, or its message does not name the cuelang.org/go version of go.mod and the core major refusal of Kernel.AcquirePlatformFromDir.
	release := schematest.CueRelease(t)
	// An independent read of the go.mod require line: a plain scan of the text.
	gomod, err := os.ReadFile(filepath.Join(schematest.LibraryRoot(t), "go.mod"))
	require.NoError(t, err)
	found := regexp.MustCompile(`(?m)^\s*(?:require\s+)?cuelang\.org/go\s+(v\d+\.\d+\.\d+\S*)`).FindSubmatch(gomod)
	require.NotNil(t, found, "go.mod has a cuelang.org/go require line")
	want := string(found[1])
	require.Regexp(t, `^v\d+\.\d+\.\d+`, release, "the helper gives a real release, not a placeholder")

	cases := map[string]struct {
		root     string
		byModule map[string][]string
		ok       bool
	}{
		"no load graph":          {ok: false},
		"module path no major":   {root: "opmodel.dev/platforms/x", ok: true},
		"core module wrong form": {root: "opmodel.dev/platforms/x@v0", byModule: map[string][]string{"opmodel.dev/platforms/x@v0": {"opmodel.dev/core"}}, ok: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var r recorder
			requireLoadGraph(&r, release, c.root, c.byModule, c.ok)
			require.NotEmpty(t, r.msg, "the check fails")
			assert.Regexp(t, `cuelang\.org/go v\d+\.\d+\.\d+ changed the load graph`, r.msg, "names the running CUE release as a version")
			assert.Contains(t, r.msg, "cuelang.org/go "+want+" changed the load graph", "names the release of the go.mod require line")
			assert.Contains(t, r.msg, "core major refusal of Kernel.AcquirePlatformFromDir", "names the refusal that depends on the read")
		})
	}

	var ok recorder
	requireLoadGraph(&ok, release, "opmodel.dev/platforms/x@v0", map[string][]string{"opmodel.dev/platforms/x@v0": {"opmodel.dev/core@v1"}}, true)
	assert.Empty(t, ok.msg, "a graph in the expected form passes")
}
