// Package schematest is a test-only helper for pointing tests at the
// workspace-local CUE module cache, and for handing a test a CUE module
// cache directory to build in.
//
// Tests across opm/schema/, opm/internal/synth/ and opm/kernel/ exercise
// the real OCILoader code path; no test-only Loader exists in the
// library. The workspace cache directory (library/.cue-cache/) is
// gitignored. First test run on a fresh checkout fetches
// opmodel.dev/core@v1 from CUE_REGISTRY (default schema.PublicRegistry →
// GHCR); subsequent runs hit the workspace cache.
//
// # Two cache tiers
//
// The module cache a test builds against has two tiers:
//
//   - The shared workspace cache ([WorkspaceCacheDir]) holds the
//     opmodel.dev namespace: opmodel.dev/core and the GHCR catalogs. It is
//     shared by every test and every test process, and nothing in the test
//     tree ever deletes from it: CUE's module cache assumes an extracted
//     directory is immutable while any process can read it, and packages
//     under `go test ./...` run as parallel processes.
//   - A private per-test cache ([PrivateCacheDir]) holds the coordinates a
//     test's in-process registry serves (test.example, testing.opmodel.dev).
//     It starts empty for every served coordinate, so a committed fixture
//     edited under a fixed version is always built from its current bytes,
//     and it is removed when the test ends. Inside it the opmodel.dev
//     subtrees are symlinks into the shared cache, so core is fetched once
//     and reused everywhere through CUE's own lock-protected fetch path.
//
// Which helper a test uses:
//
//   - Tests that serve fixtures through opm/internal/registrytest get the
//     private tier automatically; its constructors call [PrivateCacheDir].
//   - Tests that need only opmodel.dev (schema cache tests, loader tests,
//     synth unit tests, the flow and live tests) call [SetEnv] and build
//     against the shared cache directly.
//
// [LibraryRoot] gives the repo root, and [CueRelease] the cuelang.org/go
// version its go.mod requires (the release a test names in a failure message).
//
// This package is under opm/internal/ — only opm/* packages may import it.
package schematest

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"cuelang.org/go/mod/modcache"
	"golang.org/x/mod/modfile"

	"github.com/open-platform-model/library/opm/schema"
)

// sharedNamespace is the module-path namespace a private cache resolves
// through the shared workspace cache rather than privately: the
// opmodel.dev directory of each cache tier, holding core and the
// published catalogs. Served fixture prefixes are sibling top-level
// directories and never touch it.
const sharedNamespace = "opmodel.dev"

// cueModulePath is the module whose require line [CueRelease] reads.
const cueModulePath = "cuelang.org/go"

// cacheTiers are the two subtrees of a CUE module cache under mod/:
// extracted module trees and download artifacts (zip, mod, lock).
var cacheTiers = [...]string{"extract", "download"}

// LibraryRoot returns the absolute path to the library/ directory
// (the one containing go.mod, opm/, testdata/, …) resolved via
// runtime.Caller relative to this file.
func LibraryRoot(t testing.TB) string {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("schematest: runtime.Caller(0) failed")
	}
	// opm/internal/schematest/schematest.go → library/
	return filepath.Clean(filepath.Join(filepath.Dir(here), "..", "..", ".."))
}

// CueRelease returns the cuelang.org/go release the tests run against: the
// version on the cuelang.org/go require line of the go.mod at [LibraryRoot].
// A test binary records no module dependencies, so the build info cannot
// give it. It fails the test with t.Fatalf when the release cannot be found
// (no go.mod, no such line, a parse error) and never returns a placeholder.
func CueRelease(t testing.TB) string {
	t.Helper()
	path := filepath.Join(LibraryRoot(t), "go.mod")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("schematest: reading go.mod to find the cuelang.org/go release: %v", err)
	}
	mf, err := modfile.ParseLax(path, data, nil)
	if err != nil {
		t.Fatalf("schematest: parsing %s: %v", path, err)
	}
	for _, r := range mf.Require {
		if r.Mod.Path == cueModulePath {
			return r.Mod.Version
		}
	}
	t.Fatalf("schematest: %s has no require line for %s", path, cueModulePath)
	return ""
}

// WorkspaceCacheDir returns the absolute path to library/.cue-cache/ —
// the per-workspace CUE module cache shared by every test and test
// process. The directory is created lazily by [cue/load.Instances] on
// first use; tests do not need to mkdir it. Nothing in the test tree
// deletes from it (see the package doc).
func WorkspaceCacheDir(t testing.TB) string {
	t.Helper()
	return filepath.Join(LibraryRoot(t), ".cue-cache")
}

// IsolatedCacheDir returns a CUE module cache directory owned by the current
// test that shares nothing with [WorkspaceCacheDir]: a fresh temp root with no
// tier linked to the shared cache, removed at test end (read-only extracted
// directories included). Every coordinate a build under it resolves,
// opmodel.dev included, is fetched and extracted privately, so a test may
// serve a stand-in opmodel.dev/core without it ever reaching the shared tier.
// The caller points CUE_CACHE_DIR at the returned root.
func IsolatedCacheDir(t testing.TB) string {
	t.Helper()
	root := t.TempDir()
	// Registered after t.TempDir so it runs first (LIFO) and TempDir's own
	// removal then finds nothing left; a plain removal fails on the 0555
	// directories cue/load extracts, and modcache's variant restores write
	// permission first.
	t.Cleanup(func() {
		if err := modcache.RemoveAll(root); err != nil {
			t.Errorf("schematest: removing private cache %s: %v", root, err)
		}
	})
	return root
}

// PrivateCacheDir returns a CUE module cache directory owned by the
// current test: an [IsolatedCacheDir] holding mod/extract and mod/download,
// each with its opmodel.dev entry symlinked to the same directory
// of [WorkspaceCacheDir] (created empty first when the shared cache is
// cold). Every other coordinate a build under this cache resolves is
// extracted privately, so the cache is empty for a test's served fixtures
// and is removed at test end, read-only extracted directories included.
//
// The caller points CUE_CACHE_DIR at the returned root (registrytest's
// constructors do). Tests that resolve only opmodel.dev use [SetEnv]
// instead.
func PrivateCacheDir(t testing.TB) string {
	t.Helper()
	root := IsolatedCacheDir(t)
	shared := WorkspaceCacheDir(t)
	for _, tier := range cacheTiers {
		target := filepath.Join(shared, "mod", tier, sharedNamespace)
		if err := os.MkdirAll(target, 0o777); err != nil {
			t.Fatalf("schematest: creating shared %s tier: %v", tier, err)
		}
		private := filepath.Join(root, "mod", tier)
		if err := os.MkdirAll(private, 0o777); err != nil {
			t.Fatalf("schematest: creating private %s tier: %v", tier, err)
		}
		if err := os.Symlink(target, filepath.Join(private, sharedNamespace)); err != nil {
			t.Fatalf("schematest: linking %s tier to the shared cache: %v", tier, err)
		}
	}
	return root
}

// WritePkgDir writes content as file under a fresh temp directory and
// returns the directory: a single-file CUE package with no cue.mod, the
// shape the directory acquire verbs and the loader's shape gate build.
func WritePkgDir(t testing.TB, file, content string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o644); err != nil {
		t.Fatalf("schematest: writing %s: %v", file, err)
	}
	return dir
}

// WriteModuleDir is [WritePkgDir] with the file named module.cue.
func WriteModuleDir(t testing.TB, content string) string {
	t.Helper()
	return WritePkgDir(t, "module.cue", content)
}

// WriteInstanceDir is [WritePkgDir] with the file named instance.cue.
func WriteInstanceDir(t testing.TB, content string) string {
	t.Helper()
	return WritePkgDir(t, "instance.cue", content)
}

// WritePlatformDir is [WritePkgDir] with the file named platform.cue.
func WritePlatformDir(t testing.TB, content string) string {
	t.Helper()
	return WritePkgDir(t, "platform.cue", content)
}

// WriteCatalogDir is [WritePkgDir] with the file named catalog.cue.
func WriteCatalogDir(t testing.TB, content string) string {
	t.Helper()
	return WritePkgDir(t, "catalog.cue", content)
}

// SetEnv configures CUE_REGISTRY and CUE_CACHE_DIR for the test scope
// via t.Setenv. Registry defaults to [schema.PublicRegistry]; the cache
// directory is the shared [WorkspaceCacheDir]. The settings revert at
// test scope (t.Cleanup semantics).
func SetEnv(t testing.TB) {
	t.Helper()
	t.Setenv("CUE_REGISTRY", schema.PublicRegistry)
	t.Setenv("CUE_CACHE_DIR", WorkspaceCacheDir(t))
}
