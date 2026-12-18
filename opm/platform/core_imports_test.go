package platform_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/helper/platformmodule"
	"github.com/open-platform-model/library/opm/internal/loader"
	"github.com/open-platform-model/library/opm/internal/registrytest"
	"github.com/open-platform-model/library/opm/internal/schematest"
	"github.com/open-platform-model/library/opm/module"
	"github.com/open-platform-model/library/opm/platform"
)

// The tests below pin the platform-artifact requirements "A platform records
// the core imports of its modules at construction" and "The core imports are
// recorded once and do not follow a later change to Package". The render
// fixture catalog cat is on core 1 at 0.1.0; the in-process registry also
// serves its copy on core 2 at 0.3.0.
const (
	coreImportsCatOnCore1 = "0.1.0"
	coreImportsCatOnCore2 = "0.3.0"
	coreImportsCat2       = "0.1.0"
	coreImportsCoreOne    = "opmodel.dev/core@v1"
	coreImportsCoreTwo    = "opmodel.dev/core@v2"
)

// loadedPlatform serves the render fixture registry, with the copy of the
// catalog cat on core 2, writes a platform named name that registers the
// entries, loads and builds it with the kernel's loader (shape gate
// included) and constructs it with NewPlatformFromValue. It returns the
// platform and the module path of the platform module.
func loadedPlatform(t *testing.T, name string, entries ...platformmodule.Entry) (*platform.Platform, string) {
	t.Helper()
	platDir, modulePath := writtenPlatform(t, name, entries...)
	return constructedPlatform(t, platDir, loader.PlatformSpec), modulePath
}

// writtenPlatform serves the render fixture registry, with the copy of the
// catalog cat on core 2, and writes a platform named name that registers the
// entries with the kernel's helper. It returns the folder of the platform
// package and the module path of the platform module.
func writtenPlatform(t *testing.T, name string, entries ...platformmodule.Entry) (platDir, modulePath string) {
	t.Helper()
	ctx := context.Background()
	dir := filepath.Join(schematest.LibraryRoot(t), "testdata", "render", "registry")
	mapping := registrytest.NewRegistryFromDirWithCoreTwoCopy(t, dir, contractsPrefix,
		registrytest.Coordinate{Path: contractsPrefix + "/cat", Version: coreImportsCatOnCore1},
		registrytest.Coordinate{Path: contractsPrefix + "/cat", Version: coreImportsCatOnCore2})
	src, err := platformmodule.NewRegistry(platformmodule.RegistryConfig{Registry: mapping})
	require.NoError(t, err)
	deps, err := platformmodule.Closure(ctx, src, platformmodule.Roots(entries))
	require.NoError(t, err)
	modulePath = "opmodel.dev/platforms/" + name + "@v0"
	files, err := platformmodule.Generate(platformmodule.Input{
		Name: name, Type: "kubernetes", ModulePath: modulePath, Entries: entries, Deps: deps,
	})
	require.NoError(t, err)
	platDir = filepath.Join(t.TempDir(), "platform")
	require.NoError(t, files.WriteTo(platDir))
	return platDir, modulePath
}

// constructedPlatform loads and builds the platform package at platDir with
// the kernel's loader under spec, and constructs it with
// NewPlatformFromValue.
func constructedPlatform(t *testing.T, platDir string, spec loader.ArtifactSpec) *platform.Platform {
	t.Helper()
	val, err := loader.LoadDir(cuecontext.New(), &module.Source{Root: platDir}, loader.Options{}, spec)
	require.NoError(t, err, "the platform package builds")
	plat, err := platform.NewPlatformFromValue(val)
	require.NoError(t, err, "the platform is constructed from the built value")
	return plat
}

func TestCoreImports_ConstructedPlatformNamesItsModuleAndItsEnabledCatalog(t *testing.T) {
	// Scenario: A constructed platform names its module and its enabled catalog
	// Fails when: CoreImports of a platform built from a loaded package does not give the module path of the platform module, gives ok false, gives other cores than exactly opmodel.dev/core@v1 for the platform module and exactly opmodel.dev/core@v2 for the enabled catalog, or holds an entry for the disabled catalog.
	plat, modulePath := loadedPlatform(t, "core-imports-enabled",
		platformmodule.Entry{Path: contractsCat, Version: coreImportsCatOnCore2, Enable: true},
		platformmodule.Entry{Path: contractsCat2, Version: coreImportsCat2, Enable: false})

	root, byModule, ok := plat.CoreImports()

	require.True(t, ok, "a loaded package carries a load graph")
	assert.Equal(t, modulePath, root, "it names the platform module")
	assert.Equal(t, map[string][]string{
		modulePath:   {coreImportsCoreOne},
		contractsCat: {coreImportsCoreTwo},
	}, byModule, "the platform module and the enabled catalog with their cores, and no entry for the disabled catalog")
}

func TestCoreImports_ValueWithNoLoadGraphRecordsNone(t *testing.T) {
	// Scenario: A value with no load graph records none
	// Fails when: CoreImports of a platform built from a value compiled from a string gives ok true.
	plat, err := platform.NewPlatformFromValue(compilePlatformValue(t, recordedInventorySrc))
	require.NoError(t, err)

	_, _, ok := plat.CoreImports()

	assert.False(t, ok, "a value compiled from a string carries no load graph")
}

func TestCoreImports_RecordDoesNotFollowALaterChangeToPackage(t *testing.T) {
	// Scenario: The record does not follow a later change to Package
	// Fails when: CoreImports reads Package when it is called, so a platform built from a loaded package whose Package is then replaced by a value with no load graph gives ok false, or other modules or cores than those recorded at construction.
	plat, modulePath := loadedPlatform(t, "core-imports-recorded",
		platformmodule.Entry{Path: contractsCat, Version: coreImportsCatOnCore1, Enable: true})

	// Replace Package before the first read, so only a record taken at
	// construction can answer.
	plat.Package = compilePlatformValue(t, recordedInventorySrc)

	root, byModule, ok := plat.CoreImports()

	require.True(t, ok, "the record taken at construction carries the load graph")
	assert.Equal(t, modulePath, root, "it names the platform module recorded at construction")
	assert.Equal(t, map[string][]string{
		modulePath:   {coreImportsCoreOne},
		contractsCat: {coreImportsCoreOne},
	}, byModule, "the modules and cores recorded at construction")
}

func TestCoreImports_EntryWhoseEnableFieldIsUnclearIsRecorded(t *testing.T) {
	// Scenario: An entry whose enable field is unclear is recorded
	// Fails when: a #registry entry whose enable field is not concrete is left out of CoreImports, as a disabled entry is, or its catalog module is recorded with other cores than exactly opmodel.dev/core@v2.
	platDir, _ := writtenPlatform(t, "core-imports-unclear",
		platformmodule.Entry{Path: contractsCat, Version: coreImportsCatOnCore2, Enable: true})
	platFile := filepath.Join(platDir, "platform.cue")
	data, err := os.ReadFile(platFile)
	require.NoError(t, err)
	unclear := strings.Replace(string(data), "enable:   true", "enable:   _unclear && true", 1)
	require.NotEqual(t, string(data), unclear, "the entry's enable field is rewritten")
	require.NoError(t, os.WriteFile(platFile, []byte(unclear+"\n_unclear: bool\n"), 0o644))
	// The shape gate of acquire refuses an incomplete #registry entry, so
	// the package is built under the platform spec without it.
	spec := loader.PlatformSpec
	spec.CompleteEntryMaps = nil
	plat := constructedPlatform(t, platDir, spec)
	_, enableErr := plat.Package.LookupPath(cue.ParsePath(`#registry."` + contractsCat + `".enable`)).Bool()
	require.Error(t, enableErr, "the enable field cannot be read as true or false")

	_, byModule, ok := plat.CoreImports()

	require.True(t, ok, "a loaded package carries a load graph")
	assert.Equal(t, []string{coreImportsCoreTwo}, byModule[contractsCat], "the catalog of the unclear entry is recorded with exactly opmodel.dev/core@v2")
}

func TestCoreImports_RegistryThatCannotBeWalkedRecordsEveryModule(t *testing.T) {
	// Scenario: A registry that cannot be walked records every module
	// Fails when: a #registry value that cannot be walked as fields gives no entry, or an entry with other cores than exactly opmodel.dev/core@v2, for the catalog module of the load graph, so CoreImports records only the platform module and the catalog passes the core major check unchecked.
	platDir, _ := writtenPlatform(t, "core-imports-unwalkable",
		platformmodule.Entry{Path: contractsCat, Version: coreImportsCatOnCore2, Enable: true})
	platFile := filepath.Join(platDir, "platform.cue")
	data, err := os.ReadFile(platFile)
	require.NoError(t, err)
	// #registry becomes an unresolved disjunction of two structs that differ
	// only in a hidden field: it still holds the entry, and the package still
	// imports the catalog, but the value has no single struct to walk.
	unwalkable := string(data) + "\n#registry: _unwalkable\n_unwalkable: {_a: 1} | {_b: 2}\n"
	require.NoError(t, os.WriteFile(platFile, []byte(unwalkable), 0o644))
	// The shape gate of acquire refuses a #registry it cannot walk, so the
	// package is built under the platform spec without it.
	spec := loader.PlatformSpec
	spec.CompleteEntryMaps = nil
	plat := constructedPlatform(t, platDir, spec)
	_, fieldsErr := plat.Package.LookupPath(cue.ParsePath("#registry")).Fields()
	require.Error(t, fieldsErr, "the #registry value cannot be walked as fields")

	_, byModule, ok := plat.CoreImports()

	require.True(t, ok, "a loaded package carries a load graph")
	assert.Equal(t, []string{coreImportsCoreTwo}, byModule[contractsCat], "the catalog module of the load graph is recorded with exactly opmodel.dev/core@v2")
}

func TestCoreImports_ChangingTheReturnedMapLeavesTheRecord(t *testing.T) {
	// Scenario: The record does not follow a later change to Package
	// Fails when: CoreImports returns the recorded map or its lists themselves, so a caller who deletes or adds a key or changes a list of the returned map changes what the next call gives.
	plat, modulePath := loadedPlatform(t, "core-imports-copy",
		platformmodule.Entry{Path: contractsCat, Version: coreImportsCatOnCore1, Enable: true})

	_, first, ok := plat.CoreImports()
	require.True(t, ok)
	require.Contains(t, first, modulePath)
	require.Contains(t, first, contractsCat)
	first[modulePath][0] = coreImportsCoreTwo
	delete(first, contractsCat)
	first["example.com/other@v0"] = []string{coreImportsCoreTwo}

	_, next, ok := plat.CoreImports()

	require.True(t, ok)
	assert.Equal(t, map[string][]string{
		modulePath:   {coreImportsCoreOne},
		contractsCat: {coreImportsCoreOne},
	}, next, "the next call gives the record, not the caller's changes")
}

func TestCoreImports_StructLiteralDecodesOnceOnItsFirstCoreImportsCall(t *testing.T) {
	// Scenario: A struct-literal platform decodes its facts once
	// Scenario: A platform the constructor did not build decodes Package on its first call
	// Fails when: a platform the constructor did not build, given CoreImports as its first call, does not decode Package there, decodes it again on a later call, or keeps other facts than the constructor records, so that after its Package is replaced by the zero value CoreImports gives ok false or other modules or cores, Contracts refuses or gives another inventory, or CoreFloor refuses.
	built, modulePath := loadedPlatform(t, "core-imports-literal",
		platformmodule.Entry{Path: contractsCat, Version: coreImportsCatOnCore1, Enable: true})
	wantInv, err := built.Contracts()
	require.NoError(t, err, "the constructed platform decodes its inventory")
	literal := &platform.Platform{Metadata: built.Metadata, Package: built.Package}
	wantImports := map[string][]string{
		modulePath:   {coreImportsCoreOne},
		contractsCat: {coreImportsCoreOne},
	}

	root, byModule, ok := literal.CoreImports()

	require.True(t, ok, "the first call decodes the load graph of Package")
	assert.Equal(t, modulePath, root, "it names the platform module")
	assert.Equal(t, wantImports, byModule, "the platform module and the enabled catalog with their cores")

	// Zero Package after the first call: only the result of that one decode
	// can answer every later call.
	literal.Package = cue.Value{}

	root, byModule, ok = literal.CoreImports()
	require.True(t, ok, "a later CoreImports call reads the first decode, not Package")
	assert.Equal(t, modulePath, root)
	assert.Equal(t, wantImports, byModule)
	gotInv, err := literal.Contracts()
	require.NoError(t, err, "Contracts reads the facts decoded on the first CoreImports call")
	assert.Equal(t, wantInv, gotInv, "the same inventory the constructor records")
	assert.NoError(t, literal.CoreFloor(), "CoreFloor reads the facts decoded on the first CoreImports call")
}
