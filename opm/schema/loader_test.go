package schema_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/internal/modversion"
	"github.com/open-platform-model/library/opm/internal/registrytest"
	"github.com/open-platform-model/library/opm/internal/schematest"
	"github.com/open-platform-model/library/opm/schema"
)

// TestOCILoader_ZeroValueResolvesDefault asserts that
// (schema.OCILoader{}).Load works in an environment with CUE_REGISTRY
// and CUE_CACHE_DIR set, threads the env into load.Config.Env, and
// returns a non-zero cue.Value carrying the OPM core definitions.
func TestOCILoader_ZeroValueResolvesDefault(t *testing.T) {
	schematest.SetEnv(t)
	ctx := cuecontext.New()

	val, err := schema.OCILoader{}.Load(ctx)
	require.NoError(t, err, "zero-value OCILoader must resolve the default module")
	require.True(t, val.Exists(), "loaded schema cue.Value must exist")

	for _, def := range []string{"#ModuleInstance", "#Module", "#Platform"} {
		assert.True(t,
			val.LookupPath(cue.ParsePath(def)).Exists(),
			"loaded schema must expose %s", def,
		)
	}
}

// TestOCILoader_ExplicitOverridesBeatEnv asserts that explicit Module,
// Registry, and CacheDir fields take precedence over the corresponding
// environment variables. We point the env at unusable values; the load
// must still succeed because the explicit override wins.
func TestOCILoader_ExplicitOverridesBeatEnv(t *testing.T) {
	// Set env to bogus values; the explicit struct fields must win.
	t.Setenv("CUE_REGISTRY", "ghcr.io/does-not-exist")
	t.Setenv("CUE_CACHE_DIR", filepath.Join(t.TempDir(), "wrong-env-cache"))

	cacheDir := newCleanableCacheDir(t)
	ctx := cuecontext.New()
	val, err := schema.OCILoader{
		Registry: schema.PublicRegistry,
		CacheDir: cacheDir,
	}.Load(ctx)
	require.NoError(t, err, "explicit overrides must beat env: %v", err)
	require.True(t, val.Exists())
	require.True(t,
		val.LookupPath(cue.ParsePath("#ModuleInstance")).Exists(),
		"loaded schema must expose #ModuleInstance",
	)

	// Sanity: the explicit cacheDir contains an extract directory after
	// the load, proving the override flowed into CUE.
	entries, _ := os.ReadDir(filepath.Join(cacheDir, "mod", "extract"))
	require.NotEmpty(t, entries, "explicit CacheDir must be populated by the load")
}

// newCleanableCacheDir returns a fresh cache directory whose contents
// will be cleaned up at test end. CUE materializes extract trees with
// read-only files; t.TempDir's RemoveAll cannot remove them directly,
// so the cleanup chmods the tree writable first.
func newCleanableCacheDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "schema-test-cache-*")
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}
			_ = os.Chmod(p, 0o700)
			return nil
		})
		_ = os.RemoveAll(dir)
	})
	return dir
}

// TestOCILoader_ModuleOverride pins the schema-dispatch scenario "A bare
// major resolves within its major (opt-in)": an explicit bare-major Module
// expands to the newest published release of that major, and the resolved
// value still exposes the schema. The newest release of the major is never
// below the release the default pins, which is published on that major, and
// it is a release: a -0.dev. snapshot never outranks one.
func TestOCILoader_ModuleOverride(t *testing.T) {
	schematest.SetEnv(t)
	cache := &schema.Cache{Loader: schema.OCILoader{Module: "opmodel.dev/core@v1"}}

	val, err := cache.Get()
	require.NoError(t, err)
	require.True(t, val.Exists())
	require.True(t, val.LookupPath(cue.ParsePath("#ModuleInstance")).Exists())

	resolved := cache.ResolvedVersion()
	if resolved == "" {
		t.Skip("CUE SDK did not surface a parseable version in build.Instance.Root; " +
			"ResolvedVersion is diagnostic-only, skip when unavailable")
	}
	assert.True(t, strings.HasPrefix(resolved, "v1."), "the bare major resolves within v1, got %q", resolved)
	assert.NotContains(t, resolved, "-0.dev.", "a snapshot never outranks a release")
	cmp, err := modversion.Compare(resolved, schema.DefaultSchemaVersion())
	require.NoError(t, err)
	assert.GreaterOrEqual(t, cmp, 0,
		"the newest v1 release %s must not be below the published default %s", resolved, schema.DefaultSchemaVersion())
}

// schema-dispatch spec, "Caller-pinned earlier major still loads": a caller
// pin of an exact release resolves exactly that release, and no code path
// upgrades or rewrites it to the default or to the newest release.
func TestOCILoader_CallerPinnedReleaseLoadsExactly(t *testing.T) {
	schematest.SetEnv(t)
	const pinned = "v1.0.0-alpha.1"
	cache := &schema.Cache{Loader: schema.OCILoader{Module: "opmodel.dev/core@" + pinned}}

	val, err := cache.Get()
	require.NoError(t, err)
	require.True(t, val.Exists(), "the pinned release returns its schema value")

	resolved := cache.ResolvedVersion()
	if resolved == "" {
		t.Skip("CUE SDK did not surface a parseable version in build.Instance.Root; " +
			"ResolvedVersion is diagnostic-only, skip when unavailable")
	}
	assert.Equal(t, pinned, resolved, "the caller's pin is loaded as it is")
}

// test-fixture-registry spec, "Schema cache test": a schema test configured
// with the shared-cache helper loads the default core, on major 1, from the
// shared workspace cache, and no private cache is created for it.
func TestOCILoader_DefaultResolvesFromSharedCache(t *testing.T) {
	schematest.SetEnv(t)
	shared := schematest.WorkspaceCacheDir(t)
	require.Equal(t, shared, os.Getenv("CUE_CACHE_DIR"), "the shared-cache helper points CUE_CACHE_DIR at the workspace cache")

	cache := &schema.Cache{Loader: schema.OCILoader{}}
	_, err := cache.Get()
	require.NoError(t, err)

	resolved := cache.ResolvedVersion()
	if resolved == "" {
		t.Skip("CUE SDK did not surface a parseable version in build.Instance.Root; " +
			"ResolvedVersion is diagnostic-only, skip when unavailable")
	}
	assert.True(t, strings.HasPrefix(resolved, "v1."), "the default loads opmodel.dev/core@v1, got %q", resolved)
	extracted := filepath.Join(shared, "mod", "extract", "opmodel.dev", "core@"+resolved)
	assert.DirExists(t, extracted, "the default resolves from the shared workspace cache")
	assert.Equal(t, shared, os.Getenv("CUE_CACHE_DIR"), "no private cache replaced the shared one")
}

// TestOCILoader_LoadFailureWrapped asserts that a load failure surfaces
// as a non-nil error whose message identifies the module being loaded.
func TestOCILoader_LoadFailureWrapped(t *testing.T) {
	t.Setenv("CUE_REGISTRY", "")
	t.Setenv("CUE_CACHE_DIR", t.TempDir())

	ctx := cuecontext.New()
	val, err := schema.OCILoader{
		Module: "does-not-exist.example/missing@v0.0.1",
	}.Load(ctx)
	require.Error(t, err, "missing module must surface as a load error")
	assert.False(t, val.Exists())
	assert.True(t,
		strings.Contains(err.Error(), "does-not-exist.example/missing"),
		"error message must name the failing module: %v", err,
	)
}

// unbuildableCore is a stand-in core module that loads cleanly but does
// not build: #Broken references a field nothing defines.
const unbuildableCore = `package core

#ModuleInstance: {}
#Broken: undefinedReference
`

// TestOCILoader_UnbuildableModuleIsALoadFailure asserts that a core module
// whose files load but whose built value carries an error comes back as
// the zero value and an error naming the module, never as the errored
// value with a nil error.
func TestOCILoader_UnbuildableModuleIsALoadFailure(t *testing.T) {
	registrytest.NewRegistryWithCore(t, unbuildableCore)

	val, err := schema.OCILoader{}.Load(cuecontext.New())
	require.Error(t, err, "a module that does not build must be a load failure")
	assert.False(t, val.Exists(), "the errored value must not be returned")
	assert.Contains(t, err.Error(), schema.DefaultSchemaModule)
	assert.Contains(t, err.Error(), "undefinedReference")
}

// TestOCILoader_NilContextRejected asserts the loader rejects a nil
// *cue.Context with a non-nil error rather than panicking.
func TestOCILoader_NilContextRejected(t *testing.T) {
	val, err := schema.OCILoader{}.Load(nil)
	require.Error(t, err)
	assert.False(t, val.Exists())
}

// TestOCILoader_DoesNotMutateProcessEnv asserts the loader does not set
// or modify CUE_REGISTRY in the process environment when an explicit
// Registry override is used.
func TestOCILoader_DoesNotMutateProcessEnv(t *testing.T) {
	schematest.SetEnv(t)
	expected := os.Getenv("CUE_REGISTRY")
	require.NotEmpty(t, expected, "test setup must set CUE_REGISTRY")

	ctx := cuecontext.New()
	_, err := schema.OCILoader{
		Registry: "different=ghcr.io/somewhere-else",
	}.Load(ctx)
	// Whether the load succeeds depends on the override; we only care
	// about env-mutation contract.
	_ = err

	assert.Equal(t,
		expected,
		os.Getenv("CUE_REGISTRY"),
		"OCILoader.Load MUST NOT mutate process CUE_REGISTRY",
	)
}

// TestPublicRegistry_Value pins the documented registry mapping. Bumping
// this requires a coordinated docs update (README.md,
// docs/getting-started.md, AGENTS.md).
func TestPublicRegistry_Value(t *testing.T) {
	const expected = "opmodel.dev=ghcr.io/open-platform-model,registry.cue.works"
	assert.Equal(t, expected, schema.PublicRegistry)
}

// TestDefaultSchemaModule_PinsVerifiedRelease asserts the shape of the
// default schema identifier (spec schema-dispatch, "The default is on core
// major 1" and "The pin assertion checks shape, not the release"): an exact
// core release on the v1 major, never the floating major. It does not repeat
// the release as a literal, so advancing the default edits only the
// constant; the deliberate re-verification of the glue and the fixtures is
// the review of the change that advances it.
func TestDefaultSchemaModule_PinsVerifiedRelease(t *testing.T) {
	path, version, ok := strings.Cut(schema.DefaultSchemaModule, "@")
	require.True(t, ok, "the default names a version: %s", schema.DefaultSchemaModule)
	assert.Equal(t, "opmodel.dev/core", path, "the default names the core module")
	assert.True(t, strings.HasPrefix(version, "v1."),
		"the default must name a release on the v1 major: %s", schema.DefaultSchemaModule)
	assert.False(t, strings.HasSuffix(schema.DefaultSchemaModule, "@v1"),
		"the default must name an exact release, never the floating major")
	pinnedVersion, pinned := schema.OCILoader{}.PinnedVersion()
	assert.True(t, pinned, "the default must be a full release: %s", schema.DefaultSchemaModule)
	assert.Equal(t, schema.DefaultSchemaVersion(), pinnedVersion)
}

// TestDefaultSchemaVersion_IsTheDefaultModulesVersion pins the accessor to
// the version suffix of DefaultSchemaModule: a generated platform module
// (opm/helper/platformmodule) pins core at exactly this release by default.
func TestDefaultSchemaVersion_IsTheDefaultModulesVersion(t *testing.T) {
	assert.True(t, strings.HasPrefix(schema.DefaultSchemaVersion(), "v1."),
		"the default version is a v1 release: %s", schema.DefaultSchemaVersion())
	assert.Equal(t, "opmodel.dev/core@"+schema.DefaultSchemaVersion(), schema.DefaultSchemaModule)
}

// schema-dispatch spec, "The constants name release 1.2.0": the first core
// release of each field the kernel reads is 1.2.0 on core major 1, for the
// provider count and for the provider set of a catalog alike.
func TestSinceConstants_NameRelease120(t *testing.T) {
	assert.Equal(t, "1.2.0", schema.ProvidedBySince)
	assert.Equal(t, "1.2.0", schema.ProvidesSince)
}

// schema-dispatch spec, "A platform between the floor and the default
// renders": the floor is a release of the default's major and never above
// the release the default pins, so a platform pinning the floor is accepted
// by a kernel on the default.
func TestProvidedBySince_IsNotAboveTheDefault(t *testing.T) {
	floor := "v" + schema.ProvidedBySince
	assert.Equal(t, modversion.Major(schema.DefaultSchemaVersion()), modversion.Major(floor),
		"the floor %s is on the major of the default %s", floor, schema.DefaultSchemaVersion())
	cmp, err := modversion.Compare(floor, schema.DefaultSchemaVersion())
	require.NoError(t, err)
	assert.LessOrEqual(t, cmp, 0, "the floor %s must not be above the default %s", floor, schema.DefaultSchemaVersion())
}

// TestOCILoader_PinnedVersion pins the schema-dispatch requirement "OCILoader
// reports its pinned core release without any I/O": the accessor reads the release off
// the module identifier and reports one only for a full release. No test case
// sets CUE_REGISTRY or a cache: the accessor does no I/O.
func TestOCILoader_PinnedVersion(t *testing.T) {
	t.Setenv("CUE_REGISTRY", "")
	t.Setenv("CUE_CACHE_DIR", t.TempDir())

	for name, tc := range map[string]struct {
		module string
		want   string
		pinned bool
	}{
		"default":            {"", schema.DefaultSchemaVersion(), true},
		"explicit alpha pin": {"opmodel.dev/core@v2.0.0-alpha.4", "v2.0.0-alpha.4", true},
		"explicit beta pin":  {"opmodel.dev/core@v2.0.0-beta.1", "v2.0.0-beta.1", true},
		"bare major":         {"opmodel.dev/core@v2", "", false},
		"malformed":          {"opmodel.dev/core@banana", "", false},
		"no version":         {"opmodel.dev/core", "", false},
	} {
		t.Run(name, func(t *testing.T) {
			got, pinned := schema.OCILoader{Module: tc.module}.PinnedVersion()
			assert.Equal(t, tc.pinned, pinned)
			assert.Equal(t, tc.want, got)
		})
	}
}

// fetch-error-classification spec: the schema load classifies a fetch
// failure inside its own wrap, so an unreachable registry is transient.
func TestOCILoader_UnreachableRegistryIsTransient(t *testing.T) {
	_, err := schema.OCILoader{
		Module:   "opmodel.dev/core@v2.0.0",
		Registry: registrytest.UnreachableRegistry(t),
		CacheDir: schematest.IsolatedCacheDir(t),
	}.Load(cuecontext.New())
	require.Error(t, err)
	var fe *oerrors.FetchError
	require.True(t, errors.As(err, &fe), "a *FetchError in %q", err)
	assert.Equal(t, oerrors.FetchUnreachable, fe.Kind)
	assert.ErrorIs(t, err, oerrors.ErrTransient)
	assert.True(t, strings.HasPrefix(err.Error(), `schema OCILoader: loading "opmodel.dev/core@v2.0.0": `), err.Error())
}
