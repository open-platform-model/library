// Package registrytest provides an in-memory OCI registry harness for tests
// that need catalogs and modules resolvable by import without a live
// registry.
//
// It stands up a [modregistrytest] registry serving inline `c.#Catalog` and
// `c.#Module` fixtures under the [CatalogPrefix] module path (or a committed
// fixture tree, [NewRegistryFromDir]). The CUE_REGISTRY mapping routes the
// test prefix to the in-process host and leaves every other path on the
// public registry.
//
// Every constructor points CUE_CACHE_DIR at a private per-test module cache
// ([schematest.PrivateCacheDir]): served coordinates extract into it fresh,
// so a committed fixture edited under a fixed version is always built from
// its current bytes and two test processes never read or write the same
// fixture directory; the opmodel.dev tier of that cache is the shared
// workspace cache, so opmodel.dev/core@v1 stays warm across tests and
// processes. The two exceptions are [NewRegistryWithCore] and
// [NewRegistryFromDirWithCoreZeroCopy], which serve a stand-in
// opmodel.dev/core and therefore use a cache that shares nothing
// ([schematest.IsolatedCacheDir]). Nothing here deletes from the shared
// cache: CUE's module cache assumes an extracted directory is immutable while
// any process can read it.
//
// It lives under opm/internal/ so it stays out of the library's public SemVer
// surface (kernel neutrality) while remaining importable from any opm/* test
// package. The kernel render tests and the loader tests share it so registry
// semantics never drift between them.
package registrytest

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"cuelang.org/go/mod/modconfig"
	"cuelang.org/go/mod/modregistrytest"
	"cuelang.org/go/mod/module"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/internal/modversion"
	"github.com/open-platform-model/library/opm/internal/schematest"
	"github.com/open-platform-model/library/opm/schema"
)

// CatalogPrefix is the module-path prefix every in-memory catalog fixture lives
// under. The CUE_REGISTRY mapping routes this prefix to the in-process registry
// while opmodel.dev (core@v1) still resolves from the public registry / warm
// workspace cache.
const CatalogPrefix = "test.example"

// CatalogFixture is one (path, version) catalog module published into the
// in-memory registry. Body is the catalog package body that follows the bare
// `c.#Catalog` line (see [BuildCatalog]).
type CatalogFixture struct {
	Path    string // module path without the @major suffix, e.g. "test.example/x/cat"
	Version string // bare SemVer, e.g. "0.1.0"
	Body    string // catalog package body (metadata + #transformers)

	// Deps lists any module deps BEYOND opmodel.dev/core the fixture's
	// cue.mod/module.cue declares, keyed by major-qualified path → bare
	// SemVer (as [ModuleFixture.Deps] does). cue/load expands the whole
	// module graph, so every path listed here MUST also be served by the
	// same registry, whether or not Body imports it.
	Deps map[string]string
}

// TxFixture describes one transformer to author into a test catalog: its kebab
// name plus the short names of the resources it requires (the demands the
// render build's matcher buckets on). Output is an optional inline
// `#transform.output` literal (a CUE struct or list expression); when empty it
// defaults to an empty struct. Trait demands are authored by the committed
// render fixtures (testdata/render/registry), not generated here.
type TxFixture struct {
	Name      string
	Resources []string
	Output    string // optional inline #transform.output literal; "" → "{}"
}

// UniquePath returns a catalog module path derived from the current test's
// name. Each test builds against its own private module cache, so the name
// carries no isolation duty; it makes a fixture's coordinate readable in
// diagnostics and cache listings.
func UniquePath(t *testing.T, leaf string) string {
	t.Helper()
	s := strings.ToLower(t.Name())
	s = strings.NewReplacer("/", "-", "_", "-").Replace(s)
	return CatalogPrefix + "/" + s + "/" + leaf
}

// ModuleFixture is one (path, version) #Module published into the in-memory
// registry. File is the full module CUE file content (package clause + imports +
// the c.#Module embed and author-set metadata); Deps lists any module deps
// BEYOND opmodel.dev/core that File imports (e.g. a catalog the module
// references), keyed by major-qualified path → bare SemVer. See [BuildModuleFile].
type ModuleFixture struct {
	Path    string            // module path without @major, e.g. "test.example/x/modules/hello"
	Version string            // bare SemVer, e.g. "0.0.2"
	File    string            // full module.cue contents
	Deps    map[string]string // extra deps: "<path>@vN" → bare SemVer (core is added automatically)

	// Extra holds additional files the module archive carries beside
	// module.cue and cue.mod/module.cue, keyed by slash path relative to the
	// module root ("LICENSE", "docs/README.md", "sub/extra.cue").
	Extra map[string]string
}

// DefaultCoreVersion is the opmodel.dev/core version every registrytest
// fixture declares, and the version a test writes into any module file it
// authors beside them (a platform module importing a served catalog, an
// instance module importing a served module). It is derived from
// [schema.DefaultSchemaModule], never kept as a second literal, so a default
// move edits only the constant: the kernel builds on one core major
// (opmodel.dev/core@v1), so no fixture pins another line. It is set once
// and never written.
var DefaultCoreVersion = schema.DefaultSchemaVersion()

// ContractAPIVersion is the contract level every generated v2 fixture
// primitive declares. Core v2 keys contracts by the primitive's own
// apiVersion (enhancement 0010), not by the catalog's build version.
const ContractAPIVersion = "v1"

// PrimitiveMatchKey is the matchLabels key every generated v2 fixture
// primitive authors (valued with the primitive's short name). Mirrors the
// real catalog's shape: matching identity lives in matchLabels (enhancement 0010)
// with a transitional duplicate under metadata.labels.
const PrimitiveMatchKey = "opm.test/primitive"

// coreDep returns the major-qualified core module path for a full core version:
// "v1.2.0" → "opmodel.dev/core@v1". The emitted import line and the
// declared dep are both derived from it so they can never disagree on the
// major.
func coreDep(coreVersion string) string {
	return modversion.CoreModule + "@" + modversion.Major(coreVersion)
}

// NewCatalogRegistry stands up an in-memory OCI registry serving the given
// catalog fixtures and configures CUE_REGISTRY / CUE_CACHE_DIR for the test
// scope: the test prefix routes to the in-process host (+insecure), while
// opmodel.dev/core resolves from the public registry via the shared
// workspace cache; served fixtures extract into the test's private cache.
// Returns the CUE_REGISTRY mapping string. The registry is torn down at test
// end.
//
// Fixture layout follows modregistrytest.New: one directory per (module,
// version) named "<path with / → _>_v<X.Y.Z>", each holding cue.mod/module.cue
// (module + language version + the opmodel.dev/core dep) and catalog.cue
// (package body importing core and unifying c.#Catalog).
func NewCatalogRegistry(t *testing.T, fixtures ...CatalogFixture) string {
	t.Helper()

	mapfs := fstest.MapFS{}
	addCatalogs(mapfs, fixtures...)
	return buildRegistry(t, mapfs)
}

// NewModuleRegistry stands up an in-memory OCI registry serving the given module
// AND catalog fixtures from one host, configuring CUE_REGISTRY / CUE_CACHE_DIR
// exactly like [NewCatalogRegistry]. Catalogs published here are resolvable as
// transitive deps of the modules. Returns the CUE_REGISTRY mapping string.
func NewModuleRegistry(t *testing.T, modules []ModuleFixture, catalogs []CatalogFixture) string {
	t.Helper()

	mapfs := fstest.MapFS{}
	addCatalogs(mapfs, catalogs...)
	addModules(mapfs, modules...)
	return buildRegistry(t, mapfs)
}

// NewRegistryWithCore stands up an in-memory OCI registry serving the given
// modules AND a stand-in opmodel.dev/core at [DefaultCoreVersion], whose one
// package file (package core) is coreFile. Both opmodel.dev and [CatalogPrefix]
// route to the in-process host, and CUE_CACHE_DIR is an
// [schematest.IsolatedCacheDir]: nothing resolves from the public registry
// and the stand-in core never reaches the shared workspace cache. Returns the
// CUE_REGISTRY mapping string.
//
// It exists for tests that need the core a module's own cue.mod resolves
// inside a build to differ from the real schema (a core lacking a
// definition); every other test keeps the real core from the warm workspace
// cache through [NewModuleRegistry].
func NewRegistryWithCore(t *testing.T, coreFile string, modules ...ModuleFixture) string {
	t.Helper()

	mapfs := fstest.MapFS{}
	coreDir := strings.ReplaceAll(modversion.CoreModule, "/", "_") + "_" + DefaultCoreVersion
	mapfs[coreDir+"/cue.mod/module.cue"] = &fstest.MapFile{Data: fmt.Appendf(nil,
		"module: %q\nlanguage: version: %q\n", coreDep(DefaultCoreVersion), modversion.LanguageFloor,
	)}
	mapfs[coreDir+"/core.cue"] = &fstest.MapFile{Data: []byte(coreFile)}
	addModules(mapfs, modules...)

	reg, err := modregistrytest.New(mapfs, "")
	require.NoError(t, err, "stand up in-memory registry")
	t.Cleanup(reg.Close)

	registry := "opmodel.dev=" + reg.Host() + "+insecure," + CatalogPrefix + "=" + reg.Host() + "+insecure"
	t.Setenv("CUE_REGISTRY", registry)
	t.Setenv("CUE_CACHE_DIR", schematest.IsolatedCacheDir(t))
	return registry
}

// NewRegistryFromDir stands up an in-memory OCI registry serving the modules
// laid out under dir in modregistrytest's own layout (one directory per
// (module, version) named "<path with / → _>_v<X.Y.Z>", each a complete
// module tree with its cue.mod/module.cue) and configures CUE_REGISTRY /
// CUE_CACHE_DIR for the test scope: prefix (a module path prefix such as
// "testing.opmodel.dev/library-render") routes to the in-process host
// (+insecure) while everything else, opmodel.dev/core included, resolves from
// the public registry via the shared workspace cache. It serves COMMITTED
// fixture trees (e.g. testdata/render/registry) rather than generated ones;
// because the test's module cache is private and starts empty for every
// served coordinate, a fixture edited under a fixed version is built from
// its current bytes, never from what an earlier run cached. Returns the
// CUE_REGISTRY mapping string.
func NewRegistryFromDir(t *testing.T, dir, prefix string) string {
	t.Helper()
	require.NotEmpty(t, prefix, "a module path prefix routes the fixture tree to the in-process host")

	return serveTree(t, readTree(t, dir), prefix)
}

// CoreTwoRelease is the opmodel.dev/core@v2 release the core 2 copy of a
// served catalog pins, and the release a test pins when it writes a module
// on core 2 beside the served tree. It is the one place a core 2 release is
// spelled in this package.
const CoreTwoRelease = "v2.0.0-beta.4"

// CoreZeroRelease is the release of the stand-in opmodel.dev/core@v0 that
// [NewRegistryFromDirWithCoreZeroCopy] serves. No release of core 0 on the
// public registry can build on a platform on core 1: its #Catalog refuses a
// module path with a major, which the #registry key of core 1 requires. The
// stand-in carries the files of the kernel's own core release under the
// module path of major 0, so it is a lower major whose shapes agree with core
// 1, as the shapes of core 2 do. It is the one place a core 0 release is
// spelled in this package.
const CoreZeroRelease = "v0.99.0"

// Coordinate names one served catalog build: its module path without the
// @major suffix and its bare SemVer.
type Coordinate struct {
	Path    string
	Version string
}

// NewRegistryFromDirWithCoreTwoCopy serves the tree under dir as
// [NewRegistryFromDir] does and, beside it, a copy of the committed catalog
// from at the coordinate to, with its core import, core pin and catalog
// version moved to core 2 ([CoreTwoRelease]). The copy may sit at the same
// path as the catalog under a new version, or at a new path. It fails the
// test when the catalog at from is not in the tree or does not hold the
// strings the copy moves.
func NewRegistryFromDirWithCoreTwoCopy(t *testing.T, dir, prefix string, from, to Coordinate) string {
	t.Helper()
	require.NotEmpty(t, prefix, "a module path prefix routes the fixture tree to the in-process host")

	mapfs := readTree(t, dir)
	addCoreCopy(t, mapfs, dir, CoreTwoRelease, from, to)
	return serveTree(t, mapfs, prefix)
}

// NewRegistryFromDirWithCoreZeroCopy serves the tree under dir as
// [NewRegistryFromDir] does and, beside it, a copy of the committed catalog
// from at the coordinate to, with its core import, core pin and catalog
// version moved to the stand-in core 0 ([CoreZeroRelease]). The same
// in-process host serves the stand-in and the kernel's own core release
// ([DefaultCoreVersion], read from the public registry), and the mapping
// routes opmodel.dev/core to it. CUE_CACHE_DIR is an
// [schematest.IsolatedCacheDir], so the stand-in never reaches the shared
// workspace cache. It fails the test when the catalog at from is not in the
// tree or does not hold the strings the copy moves.
func NewRegistryFromDirWithCoreZeroCopy(t *testing.T, dir, prefix string, from, to Coordinate) string {
	t.Helper()
	require.NotEmpty(t, prefix, "a module path prefix routes the fixture tree to the in-process host")

	mapfs := readTree(t, dir)
	addCoreCopy(t, mapfs, dir, CoreZeroRelease, from, to)

	kernelDir := strings.ReplaceAll(modversion.CoreModule, "/", "_") + "_" + DefaultCoreVersion
	zeroDir := strings.ReplaceAll(modversion.CoreModule, "/", "_") + "_" + CoreZeroRelease
	for rel, data := range kernelCoreFiles(t) {
		mapfs[kernelDir+"/"+rel] = &fstest.MapFile{Data: data}
		moved := strings.ReplaceAll(string(data), coreDep(DefaultCoreVersion), coreDep(CoreZeroRelease))
		mapfs[zeroDir+"/"+rel] = &fstest.MapFile{Data: []byte(moved)}
	}
	require.Contains(t, string(mapfs[zeroDir+"/cue.mod/module.cue"].Data), coreDep(CoreZeroRelease),
		"the stand-in core declares the module path of major 0")

	reg, err := modregistrytest.New(mapfs, "")
	require.NoError(t, err, "stand up in-memory registry")
	t.Cleanup(reg.Close)
	registry := modversion.CoreModule + "=" + reg.Host() + "+insecure," +
		prefix + "=" + reg.Host() + "+insecure," + schema.PublicRegistry
	t.Setenv("CUE_REGISTRY", registry)
	t.Setenv("CUE_CACHE_DIR", schematest.IsolatedCacheDir(t))
	return registry
}

// kernelCoreFiles reads the files of the kernel's own core release
// ([DefaultCoreVersion]) from the public registry, through the shared
// workspace cache, keyed by slash path relative to the module root.
func kernelCoreFiles(t *testing.T) map[string][]byte {
	t.Helper()
	t.Setenv("CUE_CACHE_DIR", schematest.PrivateCacheDir(t))
	reg, err := modconfig.NewRegistry(&modconfig.Config{CUERegistry: schema.PublicRegistry})
	require.NoError(t, err, "a client of the public registry")
	mv, err := module.NewVersion(coreDep(DefaultCoreVersion), DefaultCoreVersion)
	require.NoError(t, err)
	loc, err := reg.Fetch(context.Background(), mv)
	require.NoError(t, err, "fetching %s", mv)

	files := map[string][]byte{}
	err = fs.WalkDir(loc.FS, loc.Dir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		data, err := fs.ReadFile(loc.FS, p)
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(p, loc.Dir), "/")
		files[rel] = data
		return nil
	})
	require.NoError(t, err, "reading %s", mv)
	require.Contains(t, files, "cue.mod/module.cue", "the core release %s has a module file", mv)
	return files
}

// addCoreCopy adds to mapfs, the tree read from dir, a copy of the catalog
// at from at the coordinate to, with its core import, core pin and catalog
// version moved to the core release coreRelease. It fails the test when the
// catalog at from is not in the tree or does not hold the strings the copy
// moves.
func addCoreCopy(t *testing.T, mapfs fstest.MapFS, dir, coreRelease string, from, to Coordinate) {
	t.Helper()
	fromDir := coordinateDir(from)
	toDir := coordinateDir(to)
	fromQualified := from.Path + "@" + modversion.Major(from.Version)
	toQualified := to.Path + "@" + modversion.Major(to.Version)

	moves := []struct{ old, new string }{
		{coreDep(DefaultCoreVersion), coreDep(coreRelease)},
		{fmt.Sprintf("%q", DefaultCoreVersion), fmt.Sprintf("%q", coreRelease)},
		{fromQualified, toQualified},
		{fmt.Sprintf("%q", from.Version), fmt.Sprintf("%q", to.Version)},
	}
	copied := 0
	for name, file := range mapfs {
		rel, ok := strings.CutPrefix(name, fromDir+"/")
		if !ok {
			continue
		}
		data := string(file.Data)
		for _, m := range moves {
			data = strings.ReplaceAll(data, m.old, m.new)
		}
		mapfs[toDir+"/"+rel] = &fstest.MapFile{Data: []byte(data)}
		copied++
	}
	require.NotZero(t, copied, "no catalog at %s in %s", fromDir, dir)
	require.Contains(t, string(mapfs[toDir+"/cue.mod/module.cue"].Data), coreRelease,
		"the copy of %s pins core %s", fromDir, coreRelease)
}

// MisfitField is the field that [MisfitCatalogTree] adds to a catalog. No
// core #Catalog declares it.
const MisfitField = "misfit"

// MisfitCatalogTree copies the committed fixture tree under dir into a folder
// of the test, adds [MisfitField] to the package file catalog.cue of the
// catalog at the coordinate at, and returns the folder. The field is declared
// beside the catalog's embedded #Catalog, so the catalog builds on its own,
// but the #Catalog of a platform's #registry entry refuses it: a platform that
// registers the catalog does not build. Serve the folder with
// [NewRegistryFromDir], or with [NewRegistryFromDirWithCoreTwoCopy] to serve
// the misfit catalog's copy on core 2. It fails the test when the tree holds
// no catalog.cue at the coordinate.
func MisfitCatalogTree(t *testing.T, dir string, at Coordinate) string {
	t.Helper()
	mapfs := readTree(t, dir)
	name := coordinateDir(at) + "/catalog.cue"
	file, ok := mapfs[name]
	require.True(t, ok, "no catalog.cue at %s in %s", coordinateDir(at), dir)
	data := append([]byte(nil), file.Data...)
	data = fmt.Appendf(data, "\n// A field that no core #Catalog declares.\n%s: true\n", MisfitField)
	mapfs[name] = &fstest.MapFile{Data: data}

	out := t.TempDir()
	for rel, f := range mapfs {
		p := filepath.Join(out, filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, f.Data, 0o644))
	}
	return out
}

// coordinateDir returns the directory name modregistrytest expects for a
// served coordinate: "<path with / → _>_v<X.Y.Z>".
func coordinateDir(c Coordinate) string {
	return strings.ReplaceAll(c.Path, "/", "_") + "_v" + modversion.Bare(c.Version)
}

// readTree reads every file under dir into an in-memory tree keyed by its
// slash path relative to dir.
func readTree(t *testing.T, dir string) fstest.MapFS {
	t.Helper()
	mapfs := fstest.MapFS{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		mapfs[filepath.ToSlash(rel)] = &fstest.MapFile{Data: data}
		return nil
	})
	require.NoError(t, err, "reading fixture registry tree %s", dir)
	return mapfs
}

// serveTree stands up the in-memory registry from mapfs and wires the test
// environment for prefix ([setEnv]). Returns the CUE_REGISTRY mapping string.
func serveTree(t *testing.T, mapfs fstest.MapFS, prefix string) string {
	t.Helper()
	reg, err := modregistrytest.New(mapfs, "")
	require.NoError(t, err, "stand up in-memory registry")
	t.Cleanup(reg.Close)
	return setEnv(t, prefix, reg.Host())
}

// setEnv wires the test environment for a registry serving prefix at host and
// returns the CUE_REGISTRY mapping: prefix routes to the in-process host
// (+insecure) and every other path to the public registry; CUE_CACHE_DIR is
// the test's private module cache, whose opmodel.dev tier is the shared
// workspace cache (see [schematest.PrivateCacheDir]). Both settings revert at
// test end.
func setEnv(t *testing.T, prefix, host string) string {
	t.Helper()
	registry := prefix + "=" + host + "+insecure," + schema.PublicRegistry
	t.Setenv("CUE_REGISTRY", registry)
	t.Setenv("CUE_CACHE_DIR", schematest.PrivateCacheDir(t))
	return registry
}

// addCatalogs writes the modregistrytest fixture files for each catalog into
// mapfs.
func addCatalogs(mapfs fstest.MapFS, fixtures ...CatalogFixture) {
	for _, f := range fixtures {
		dir := strings.ReplaceAll(f.Path, "/", "_") + "_v" + f.Version
		pkg := f.Path[strings.LastIndex(f.Path, "/")+1:]
		core := DefaultCoreVersion
		var deps strings.Builder
		fmt.Fprintf(&deps, "deps: %q: v: %q\n", coreDep(core), core)
		for p, v := range f.Deps {
			fmt.Fprintf(&deps, "deps: %q: v: %q\n", p, "v"+strings.TrimPrefix(v, "v"))
		}
		mapfs[dir+"/cue.mod/module.cue"] = &fstest.MapFile{Data: fmt.Appendf(nil,
			"module: %q\nlanguage: version: %q\n%s",
			// The module's major suffix must match the published version's major.
			f.Path+"@"+modversion.Major(f.Version), modversion.LanguageFloor, deps.String(),
		)}
		mapfs[dir+"/catalog.cue"] = &fstest.MapFile{Data: []byte(
			"package " + pkg + "\n\nimport c \"" + coreDep(core) + "\"\n\nc.#Catalog\n" + f.Body,
		)}
	}
}

// addModules writes the modregistrytest fixture files for each module into
// mapfs. Each module's cue.mod/module.cue declares opmodel.dev/core plus any
// extra Deps; the module body itself is the fixture's File verbatim.
func addModules(mapfs fstest.MapFS, modules ...ModuleFixture) {
	for _, m := range modules {
		dir := strings.ReplaceAll(m.Path, "/", "_") + "_v" + m.Version
		core := DefaultCoreVersion
		var deps strings.Builder
		fmt.Fprintf(&deps, "deps: %q: v: %q\n", coreDep(core), core)
		for p, v := range m.Deps {
			fmt.Fprintf(&deps, "deps: %q: v: %q\n", p, "v"+strings.TrimPrefix(v, "v"))
		}
		mapfs[dir+"/cue.mod/module.cue"] = &fstest.MapFile{Data: fmt.Appendf(nil,
			"module: %q\nlanguage: version: %q\n%s",
			// The module's major suffix must match the published version's major.
			m.Path+"@"+modversion.Major(m.Version), modversion.LanguageFloor, deps.String(),
		)}
		mapfs[dir+"/module.cue"] = &fstest.MapFile{Data: []byte(m.File)}
		for rel, content := range m.Extra {
			mapfs[dir+"/"+rel] = &fstest.MapFile{Data: []byte(content)}
		}
	}
}

// buildRegistry stands up the in-memory registry from mapfs and wires the test
// environment ([setEnv] for [CatalogPrefix]). Returns the CUE_REGISTRY mapping
// string.
func buildRegistry(t *testing.T, mapfs fstest.MapFS) string {
	t.Helper()

	reg, err := modregistrytest.New(mapfs, "")
	require.NoError(t, err, "stand up in-memory registry")
	t.Cleanup(reg.Close)
	return setEnv(t, CatalogPrefix, reg.Host())
}

// BuildModuleFile renders a complete module.cue for a #Module that imports the
// core schema and (optionally) a single catalog, setting the author-given
// identity metadata. When catalogImport is non-empty the module imports that
// major-qualified catalog path and references its metadata under debugValues
// (an open field), forcing the loader to resolve the catalog as a transitive
// dependency. pkg is the package clause name. The emitted core import derives
// its major from [DefaultCoreVersion], matching the dep the fixture writer
// declares; a test that needs another core version hand-authors its module
// text.
//
// The metadata shape is core v2's: modulePath is the FULL module path (major
// suffix included; pass "…/modules/hello@v0") and name MUST be its snake_case
// leaf.
func BuildModuleFile(pkg, name, modulePath, catalogImport string) string {
	dep := coreDep(DefaultCoreVersion)
	var b strings.Builder
	fmt.Fprintf(&b, "package %s\n\n", pkg)
	if catalogImport == "" {
		fmt.Fprintf(&b, "import c %q\n\n", dep)
	} else {
		fmt.Fprintf(&b, "import (\n\tc %q\n", dep)
		fmt.Fprintf(&b, "\tcat %q\n)\n\n", catalogImport)
	}
	b.WriteString("c.#Module\n")
	fmt.Fprintf(&b, "metadata: {\n\tname:       %q\n\tmodulePath: %q\n\tversion:    \"0.0.2\"\n}\n", name, modulePath)
	if catalogImport != "" {
		// Reference the imported catalog so the dep is load-bearing; debugValues
		// is an open field on #Module, so this does not trip closedness.
		b.WriteString("debugValues: catalogModulePath: cat.metadata.modulePath\n")
	}
	return b.String()
}

// BuildCatalog renders a complete catalog package body (the text after the bare
// `c.#Catalog` line) for the given module path/version and transformer
// fixtures. The #Catalog pattern stamps each transformer's metadata.modulePath
// ("<path>/transformers") and version; this only authors name, description, the
// required-primitive maps, and the transform output (from [TxFixture.Output],
// defaulting to an empty struct). The body is core v2's catalog member shape:
// members carry `apiVersion`/`catalogVersion`/an authored `fqn`, and contract
// FQNs are keyed by [ContractAPIVersion] (transformer keys stay build-keyed).
func BuildCatalog(path, version string, txs ...TxFixture) string {
	var b strings.Builder
	fmt.Fprintf(&b, "metadata: {\n\tmodulePath:  %q\n\tversion:     %q\n\tdescription: \"test catalog\"\n}\n", path+"@"+modversion.Major(version), version)
	b.WriteString("#transformers: {\n")
	for _, tx := range txs {
		fqn := fmt.Sprintf("%s/transformers/%s@%s", path, tx.Name, version)
		fmt.Fprintf(&b, "\t%q: {\n", fqn)
		b.WriteString("\t\tkind: \"ComponentTransformer\"\n")
		fmt.Fprintf(&b, "\t\tmetadata: {\n\t\t\tname:        %q\n\t\t\tdescription: %q\n\t\t\tfqn:         %q\n\t\t}\n", tx.Name, tx.Name+" transformer", fqn)
		if len(tx.Resources) > 0 {
			b.WriteString("\t\trequiredResources: {\n")
			for _, r := range tx.Resources {
				rfqn := contractFQN(path, "resources", r)
				fmt.Fprintf(&b, "\t\t\t%q: {\n", rfqn)
				b.WriteString("\t\t\t\tkind: \"Resource\"\n")
				// matchLabels is the matching identity (enhancement 0010); the
				// metadata.labels duplicate mirrors the real catalog's
				// transitional state (kept for descriptive reads).
				fmt.Fprintf(&b, "\t\t\t\tmetadata: {name: %q, modulePath: %q, apiVersion: %q, catalogVersion: %q, fqn: %q, labels: %q: %q}\n",
					r, path+"/resources", ContractAPIVersion, version, rfqn, PrimitiveMatchKey, r)
				fmt.Fprintf(&b, "\t\t\t\tmatchLabels: %q: %q\n", PrimitiveMatchKey, r)
				fmt.Fprintf(&b, "\t\t\t\tspec: %q: _\n", specField(r))
				b.WriteString("\t\t\t}\n")
			}
			b.WriteString("\t\t}\n")
		}
		out := strings.TrimSpace(tx.Output)
		if out == "" {
			out = "{}"
		}
		fmt.Fprintf(&b, "\t\t#transform: output: %s\n", out)
		b.WriteString("\t}\n")
	}
	b.WriteString("}\n")
	return b.String()
}

// contractFQN returns the FQN a generated fixture catalog keys a primitive
// under: [ContractAPIVersion]-keyed (enhancement 0010). Test harnesses
// authoring components against generated catalogs mirror this form so demanded
// keys match the glue's buckets.
func contractFQN(path, kind, name string) string {
	return fmt.Sprintf("%s/%s/%s@%s", path, kind, name, ContractAPIVersion)
}

// specField returns the camelCase field name core's #Resource / #Trait require
// under `spec`. The core schema constrains `spec` to a single field named
// strings.ToCamel(#KebabToPascal(metadata.name)); for a kebab-case resource
// name like "config-maps" that is "configMaps". Mirroring it here lets
// fixtures use real multi-word primitive names without tripping the schema's
// "field not allowed" closedness check.
func specField(name string) string {
	parts := strings.Split(name, "-")
	var b strings.Builder
	for i, p := range parts {
		if p == "" {
			continue
		}
		if i == 0 {
			b.WriteString(p)
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]))
		b.WriteString(p[1:])
	}
	return b.String()
}
