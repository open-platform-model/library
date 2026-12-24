package sourcetree

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/module"
)

const modFile = "module: \"x.example/m@v0\"\nlanguage: version: \"v0.17.0\"\n"

// overlaySource builds an overlay-mode source under root with an instance
// package in a subdirectory, the shape synth.Instance produces.
func overlaySource(root string) *module.Source {
	pkg := "opm-synth-instance"
	return &module.Source{
		Root: root,
		Pkg:  pkg,
		Overlay: map[string][]byte{
			filepath.Join(root, "cue.mod", "module.cue"):   []byte(modFile),
			filepath.Join(root, "module.cue"):              []byte("package web_app\n\nx: 1\n"),
			filepath.Join(root, pkg, "instance.cue"):       []byte([]byte("package instance\n\ny: 2\n")),
			filepath.Join(root, pkg, "values.cue"):         []byte("package instance\n\nz: 3\n"),
			filepath.Join(root, pkg, "notes.md"):           []byte("not cue"),
			filepath.Join(root, pkg, "nested", "deep.cue"): []byte("package other\n"),
		},
	}
}

// diskSource writes files (slash-relative path → contents) under a temp
// module root and returns it as an on-disk source with the given Pkg.
func diskSource(t *testing.T, pkg string, files map[string]string) *module.Source {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(content), 0o644))
	}
	return &module.Source{Root: root, Pkg: pkg}
}

func sortedKeys(overlay map[string][]byte) []string {
	keys := make([]string, 0, len(overlay))
	for k := range overlay {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func TestPackageName_Overlay(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "opm-registry-module", "web_app")

	// One clause shared by the package's files; the non-CUE file and the
	// nested directory are not part of the package.
	name, err := PackageName(overlaySource(root))
	require.NoError(t, err)
	assert.Equal(t, "instance", name)

	// The root package.
	name, err = PackageName(&module.Source{Root: root, Overlay: overlaySource(root).Overlay})
	require.NoError(t, err)
	assert.Equal(t, "web_app", name)

	// Two clauses in one directory.
	mixed := overlaySource(root)
	mixed.Overlay[filepath.Join(root, "opm-synth-instance", "other.cue")] = []byte("package other\n")
	_, err = PackageName(mixed)
	require.ErrorContains(t, err, "more than one package: [instance other]")

	// No clause at all: a clause-less file is skipped, so the directory
	// declares nothing.
	bare := &module.Source{Root: root, Pkg: "data", Overlay: map[string][]byte{
		filepath.Join(root, "data", "data.cue"): []byte("a: 1\n"),
	}}
	_, err = PackageName(bare)
	require.ErrorContains(t, err, "no package clause")

	_, err = PackageName(nil)
	require.Error(t, err)
	_, err = PackageName(&module.Source{})
	require.Error(t, err)
}

func TestPackageName_Disk(t *testing.T) {
	one := diskSource(t, "inst", map[string]string{
		"cue.mod/module.cue": modFile,
		"inst/instance.cue":  "package instance\n\ny: 2\n",
		"inst/values.cue":    "package instance\n\nz: 3\n",
		"inst/notes.md":      "package notmarkdown\n",
		"inst/nested/d.cue":  "package other\n",
	})
	name, err := PackageName(one)
	require.NoError(t, err)
	assert.Equal(t, "instance", name)

	two := diskSource(t, "", map[string]string{
		"a.cue": "package a\n",
		"b.cue": "package b\n",
	})
	_, err = PackageName(two)
	require.ErrorContains(t, err, "more than one package: [a b]")

	zero := diskSource(t, "", map[string]string{"data.cue": "a: 1\n"})
	_, err = PackageName(zero)
	require.ErrorContains(t, err, "no package clause")

	missing := &module.Source{Root: filepath.Join(t.TempDir(), "absent")}
	_, err = PackageName(missing)
	require.Error(t, err)
}

func TestOverlayFromDir_CueFilesOnly(t *testing.T) {
	src := diskSource(t, "", map[string]string{
		"cue.mod/module.cue":             modFile,
		"module.cue":                     "package m\n",
		"README.md":                      "docs",
		"cue.mod/pkg/x.example/y/y.cue":  "package y\n",
		"cue.mod/pkg/x.example/y/y.json": "{}",
		".git/config":                    "[core]",
		"sub/notes.txt":                  "text",
	})
	overlay, err := OverlayFromDir(src.Root)
	require.NoError(t, err)
	want := []string{
		filepath.Join(src.Root, "cue.mod", "module.cue"),
		filepath.Join(src.Root, "cue.mod", "pkg", "x.example", "y", "y.cue"),
		filepath.Join(src.Root, "module.cue"),
	}
	assert.Equal(t, want, sortedKeys(overlay), "only .cue files, nested cue.mod/pkg included")

	assert.Equal(t, "package m\n", string(overlay[filepath.Join(src.Root, "module.cue")]),
		"entries are the file's bytes")

	absent := filepath.Join(src.Root, "absent")
	_, err = OverlayFromDir(absent)
	require.Error(t, err)
	assert.True(t, strings.HasPrefix(err.Error(), "reading module tree "+absent+": "), "got %v", err)
	assert.ErrorIs(t, err, fs.ErrNotExist)
}

// A symlinked .cue file is read through the link under its own key; a
// symlinked directory is not descended into.
func TestOverlayFromDir_Symlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	src := diskSource(t, "", map[string]string{
		"cue.mod/module.cue": modFile,
		"real/target.cue":    "package m\n\nx: 1\n",
	})
	require.NoError(t, os.Symlink(filepath.Join(src.Root, "real", "target.cue"), filepath.Join(src.Root, "link.cue")))
	require.NoError(t, os.Symlink(filepath.Join(src.Root, "real"), filepath.Join(src.Root, "linkdir")))

	overlay, err := OverlayFromDir(src.Root)
	require.NoError(t, err)
	want := []string{
		filepath.Join(src.Root, "cue.mod", "module.cue"),
		filepath.Join(src.Root, "link.cue"),
		filepath.Join(src.Root, "real", "target.cue"),
	}
	assert.Equal(t, want, sortedKeys(overlay), "the linked file is keyed by its own path, the linked directory is skipped")
	assert.Equal(t, "package m\n\nx: 1\n", string(overlay[filepath.Join(src.Root, "link.cue")]))
}

// A root that is itself a symlink to a directory is walked through the link,
// with every key under the root as given.
func TestOverlayFromDir_SymlinkedRoot(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	src := diskSource(t, "", map[string]string{
		"cue.mod/module.cue": modFile,
		"module.cue":         "package m\n",
	})
	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(src.Root, link))

	overlay, err := OverlayFromDir(link)
	require.NoError(t, err)
	assert.Equal(t, []string{
		filepath.Join(link, "cue.mod", "module.cue"),
		filepath.Join(link, "module.cue"),
	}, sortedKeys(overlay))
}

func TestOverlayFromFS_RekeysUnderSyntheticRoot(t *testing.T) {
	fsys := fstest.MapFS{
		"mod/cue.mod/module.cue":  {Data: []byte(modFile)},
		"mod/module.cue":          {Data: []byte("package m\n")},
		"mod/LICENSE":             {Data: []byte("MIT")},
		"mod/cue.mod/pkg/a/b.cue": {Data: []byte("package b\n")},
		"other/x.cue":             {Data: []byte("package x\n")},
	}
	keyRoot := SyntheticRoot("x.example/m@v0", "v0.1.0")

	overlay, err := OverlayFromFS(fsys, "mod", keyRoot)
	require.NoError(t, err)
	want := []string{
		filepath.Join(keyRoot, "cue.mod", "module.cue"),
		filepath.Join(keyRoot, "cue.mod", "pkg", "a", "b.cue"),
		filepath.Join(keyRoot, "module.cue"),
	}
	assert.Equal(t, want, sortedKeys(overlay), "the license and the sibling tree are excluded; keys sit under the synthetic root")

	assert.Equal(t, "package m\n", string(overlay[filepath.Join(keyRoot, "module.cue")]),
		"entries are the file's bytes")

	// dir "" and "." mean the tree's root.
	for _, dir := range []string{"", "."} {
		overlay, err := OverlayFromFS(fsys, dir, keyRoot)
		require.NoError(t, err)
		assert.Contains(t, overlay, filepath.Join(keyRoot, "mod", "module.cue"), dir)
		assert.Contains(t, overlay, filepath.Join(keyRoot, "other", "x.cue"), dir)
		assert.NotContains(t, overlay, filepath.Join(keyRoot, "mod", "LICENSE"), dir)
	}

	// A tree with no .cue file yields an empty overlay, not an error; the
	// caller decides what an empty module means.
	overlay, err = OverlayFromFS(fstest.MapFS{"mod/LICENSE": {Data: []byte("MIT")}}, "mod", keyRoot)
	require.NoError(t, err)
	assert.Empty(t, overlay)

	_, err = OverlayFromFS(fsys, "absent", keyRoot)
	require.Error(t, err)
}

func TestSyntheticRoot(t *testing.T) {
	got := SyntheticRoot("x.example/modules/hello@v0", "v0.0.2")
	assert.Equal(t, filepath.Join(VolumeRoot("opm-registry-module"), "x.example~modules~hello@v0@v0.0.2"), got)
	assert.True(t, filepath.IsAbs(got))
	assert.Equal(t, got, SyntheticRoot("x.example/modules/hello@v0", "v0.0.2"), "deterministic")
	assert.NotEqual(t, got, SyntheticRoot("x.example/modules/hello@v0", "v0.0.3"))
	assert.Equal(t, got, SyntheticRoot("x.example/modules/hello@v0", "0.0.2"),
		"a bare and a v-prefixed spelling of one version give the same root")
}

// VolumeRoot is absolute on every OS, so cue/load accepts the overlay keys
// beneath it; on Windows that means it carries a volume.
func TestVolumeRoot_IsAbsolute(t *testing.T) {
	got := VolumeRoot("opm-x")
	assert.True(t, filepath.IsAbs(got), "%s is absolute", got)
	assert.Equal(t, "opm-x", filepath.Base(got))
	assert.Equal(t, filepath.VolumeName(got)+string(filepath.Separator), filepath.Dir(got), "it sits directly beneath the root")
	assert.True(t, filepath.IsAbs(SyntheticRoot("x.example/m@v0", "v0.1.0")))
}

func TestReadFile_OverlayAndDisk(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "opm-registry-module", "web_app")
	src := overlaySource(root)
	data, err := ReadFile(src, filepath.Join(root, "cue.mod", "module.cue"))
	require.NoError(t, err)
	assert.Equal(t, modFile, string(data))
	_, err = ReadFile(src, filepath.Join(root, "absent.cue"))
	require.ErrorContains(t, err, "not present in the staged overlay")
	assert.ErrorIs(t, err, fs.ErrNotExist, "a missing overlay entry is absence, checked like a missing file")

	disk := diskSource(t, "", map[string]string{"cue.mod/module.cue": modFile})
	data, err = ReadFile(disk, filepath.Join(disk.Root, "cue.mod", "module.cue"))
	require.NoError(t, err)
	assert.Equal(t, modFile, string(data))
	_, err = ReadFile(disk, filepath.Join(disk.Root, "absent.cue"))
	require.Error(t, err)
	assert.ErrorIs(t, err, fs.ErrNotExist)

	_, err = ReadFile(nil, "x")
	require.Error(t, err)
}

// CheckRootAbsent passes a missing path and refuses anything that exists at
// it, naming the role and the path: a directory holding a .cue file, a plain
// file and a dangling symlink.
func TestCheckRootAbsent(t *testing.T) {
	base := t.TempDir()

	absent := filepath.Join(base, "absent")
	require.NoError(t, CheckRootAbsent("test root", "test module", absent))

	dir := filepath.Join(base, "dir")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "injected.cue"), []byte("package x\n"), 0o644))
	file := filepath.Join(base, "file")
	require.NoError(t, os.WriteFile(file, []byte("x"), 0o644))

	cases := map[string]string{"directory": dir, "file": file}
	link := filepath.Join(base, "link")
	if err := os.Symlink(filepath.Join(base, "nowhere"), link); err == nil {
		cases["dangling symlink"] = link
	} else {
		t.Logf("skipping the symlink case: %v", err)
	}
	for name, root := range cases {
		t.Run(name, func(t *testing.T) {
			err := CheckRootAbsent("test root", "test module", root)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "test root "+root+" exists on disk; the test module is served from memory under it")
		})
	}

	// Fail closed: a parent the check cannot search makes Lstat fail with
	// something other than not-exist, and that refuses rather than passes.
	t.Run("unsearchable parent", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("directory permission bits do not deny search on Windows")
		}
		if os.Geteuid() == 0 {
			t.Skip("root ignores directory permission bits")
		}
		locked := filepath.Join(t.TempDir(), "locked")
		require.NoError(t, os.Mkdir(locked, 0o755))
		require.NoError(t, os.Chmod(locked, 0))
		t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
		err := CheckRootAbsent("test root", "test module", filepath.Join(locked, "root"))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "checking that the test root")
	})
}

// IsSynthetic is true only for a path directly under SyntheticBase, which is
// what SyntheticRoot returns; a directory-acquired root is not synthetic.
func TestIsSynthetic(t *testing.T) {
	root := SyntheticRoot("x.example/m@v0", "v0.1.0")
	assert.True(t, IsSynthetic(root))
	assert.False(t, IsSynthetic(SyntheticBase), "the base itself is not a synthetic root")
	assert.False(t, IsSynthetic(filepath.Join(root, "opm-synth-instance")), "a path beneath a root is not a root")
	assert.False(t, IsSynthetic(t.TempDir()), "a real directory is not a synthetic root")
	assert.False(t, IsSynthetic(""))
}

// embedFile is one .cue file of package m with the file attribute that
// enables embedding.
func embedFile(body string) string {
	return "@extern(embed)\n\npackage m\n\n" + body
}

func relKeys(t *testing.T, root string, overlay map[string][]byte) []string {
	t.Helper()
	out := make([]string, 0, len(overlay))
	for _, key := range sortedKeys(overlay) {
		rel, err := filepath.Rel(root, key)
		require.NoError(t, err)
		out = append(out, filepath.ToSlash(rel))
	}
	return out
}

// artifact-types spec, "Only the named files are carried".
func TestOverlayFromDir_EmbeddedFiles(t *testing.T) {
	src := diskSource(t, "", map[string]string{
		"cue.mod/module.cue": modFile,
		"module.cue": embedFile(`a: _ @embed(file="data.json")
nested: {
	b: _ @embed(glob="parts/*.yaml")
}
`),
		"data.json":     `{"k": 1}`,
		"parts/a.yaml":  "v: a\n",
		"parts/b.yaml":  "v: b\n",
		"parts/.h.yaml": "v: hidden\n",
		"parts/c.txt":   "not matched",
		"other.json":    "{}",
		"big.bin":       "x",
		".git/config":   "[core]",
	})
	overlay, err := OverlayFromDir(src.Root)
	require.NoError(t, err)
	assert.Equal(t, []string{
		"cue.mod/module.cue", "data.json", "module.cue", "parts/a.yaml", "parts/b.yaml",
	}, relKeys(t, src.Root, overlay))
	assert.Equal(t, `{"k": 1}`, string(overlay[filepath.Join(src.Root, "data.json")]))
}

// The attribute is read as CUE reads it: spaces inside the file attribute are
// allowed, and without the file attribute an embed attribute names nothing.
func TestOverlayFromDir_EmbedFileAttribute(t *testing.T) {
	src := diskSource(t, "", map[string]string{
		"cue.mod/module.cue": modFile,
		"spaced.cue":         "@extern( embed )\n\npackage m\n\na: _ @embed(file=spaced.json)\n",
		"plain.cue":          "package m\n\nb: _ @embed(file=plain.json)\n",
		"spaced.json":        "{}",
		"plain.json":         "{}",
	})
	overlay, err := OverlayFromDir(src.Root)
	require.NoError(t, err)
	assert.Equal(t, []string{"cue.mod/module.cue", "plain.cue", "spaced.cue", "spaced.json"},
		relKeys(t, src.Root, overlay))
}

// artifact-types spec, "A package in a subdirectory embeds beside itself", on
// a walk that starts below the root of its file system.
func TestOverlayFromFS_EmbeddedFilesInSubdirectory(t *testing.T) {
	fsys := fstest.MapFS{
		"mod/cue.mod/module.cue": {Data: []byte(modFile)},
		"mod/sub/x.cue": {Data: []byte(embedFile(`a: _ @embed(file="d/one.json")
b: _ @embed(glob="g/*.json")
`))},
		"mod/sub/d/one.json": {Data: []byte("{}")},
		"mod/sub/g/two.json": {Data: []byte("{}")},
		"mod/d/one.json":     {Data: []byte("{}")},
		"mod/g/two.json":     {Data: []byte("{}")},
	}
	root := VolumeRoot("opm-registry-module")
	overlay, err := OverlayFromFS(fsys, "mod", root)
	require.NoError(t, err)
	assert.Equal(t, []string{"cue.mod/module.cue", "sub/d/one.json", "sub/g/two.json", "sub/x.cue"},
		relKeys(t, root, overlay))
}

// What an embed attribute gets wrong is for the build to report: the walk
// carries what it can and fails on nothing.
func TestOverlayFromDir_EmbedLeftForTheBuild(t *testing.T) {
	src := diskSource(t, "", map[string]string{
		"cue.mod/module.cue": modFile,
		"missing.cue": embedFile(`a: _ @embed(file="absent.json")
b: _ @embed(glob="absent/*.json")
c: _ @embed(file="../out.json")
d: _ @embed(file="adir")
e: _ @embed()
f: _ @embed(file="here.json")
`),
		"broken.cue": "@extern(embed)\n\npackage m\n\n{{{\n",
		"adir/x.txt": "x",
		"here.json":  "{}",
	})
	overlay, err := OverlayFromDir(src.Root)
	require.NoError(t, err)
	assert.Equal(t, []string{"broken.cue", "cue.mod/module.cue", "here.json", "missing.cue"},
		relKeys(t, src.Root, overlay))
}
