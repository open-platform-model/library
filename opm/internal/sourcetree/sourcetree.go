// Package sourcetree walks, reads, names and writes the source tree a
// [module.Source] describes, in both of its modes: on-disk (Overlay nil, the
// tree is read from Root on the filesystem) and overlay (every file is an
// entry of Overlay, its bytes keyed by its absolute path under Root).
//
// It is under opm/internal/ so the kernel, the render stage and the loader
// share one implementation: the kernel builds an overlay from an on-disk
// instance module to layer values onto it, the registry loader builds one
// from a fetched module's filesystem under a synthetic root, and the render
// stage reads a source's module file and package clause before handing the
// tree to module.Source.WriteTo. Writing an overlay out is that method's job,
// not this package's.
//
// Both overlay walkers apply one filter: a file is included iff its name ends
// in ".cue" (the module's own cue.mod/module.cue included) or an embed
// attribute of such a file names it, by file or by glob. That keeps an
// on-disk walk from swallowing .git, vendored trees or big files beside the
// module. Directory names are not filtered, so a vendored cue.mod/pkg/**/*.cue
// is included as cue/load would read it. The embedded files have to travel
// with the overlay because a build may serve it under a root where nothing
// exists on disk.
package sourcetree

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"cuelang.org/go/cue/inject/embed"
	"cuelang.org/go/cue/parser"

	"github.com/open-platform-model/library/opm/internal/modversion"
	"github.com/open-platform-model/library/opm/module"
)

// cueSuffix is the file-name suffix the walkers include.
const cueSuffix = ".cue"

// PackageName returns the package clause shared by the .cue files directly
// inside src's package directory (Root joined with Pkg), read from the
// overlay in overlay mode and from disk otherwise. Files without a package
// clause are not part of the package and are skipped; a directory declaring
// no clause or more than one is an error naming the directory.
func PackageName(src *module.Source) (string, error) {
	if src == nil || src.Root == "" {
		return "", errors.New("source carries no module root")
	}
	pkgDir := filepath.Join(src.Root, filepath.FromSlash(src.Pkg))
	files, err := packageFiles(src, pkgDir)
	if err != nil {
		return "", err
	}
	names := map[string]bool{}
	for _, f := range files {
		data, err := ReadFile(src, f)
		if err != nil {
			return "", err
		}
		parsed, err := parser.ParseFile(f, data, parser.PackageClauseOnly)
		if err != nil {
			return "", fmt.Errorf("parsing %s: %w", f, err)
		}
		if n := parsed.PackageName(); n != "" {
			names[n] = true
		}
	}
	switch len(names) {
	case 0:
		return "", fmt.Errorf("no package clause in %s", pkgDir)
	case 1:
		for n := range names {
			return n, nil
		}
	}
	list := make([]string, 0, len(names))
	for n := range names {
		list = append(list, n)
	}
	sort.Strings(list)
	return "", fmt.Errorf("%s declares more than one package: %v", pkgDir, list)
}

// packageFiles lists the .cue files directly inside pkgDir, sorted.
func packageFiles(src *module.Source, pkgDir string) ([]string, error) {
	var files []string
	if src.Overlay != nil {
		for key := range src.Overlay {
			if filepath.Dir(key) == pkgDir && strings.HasSuffix(key, cueSuffix) {
				files = append(files, key)
			}
		}
	} else {
		entries, err := os.ReadDir(pkgDir)
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", pkgDir, err)
		}
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), cueSuffix) {
				files = append(files, filepath.Join(pkgDir, e.Name()))
			}
		}
	}
	sort.Strings(files)
	return files, nil
}

// OverlayFromDir reads every .cue file under root (the module's own
// cue.mod/module.cue included), and every file their embed attributes name,
// into an overlay map keyed by the file's path under root; pass an absolute
// root so the keys are the absolute paths cue/load expects. It is
// [OverlayFromFS] over the directory, keyed under root itself, so the overlay
// mirrors the on-disk tree rather than re-deciding what cue/load includes. A symlinked .cue file is read through
// the link under its own key; a symlinked directory is not descended into.
func OverlayFromDir(root string) (map[string][]byte, error) {
	overlay, err := OverlayFromFS(os.DirFS(root), ".", root)
	if err != nil {
		return nil, fmt.Errorf("reading module tree %s: %w", root, err)
	}
	return overlay, nil
}

// OverlayFromFS reads every .cue file under dir of fsys (an io/fs tree with
// slash paths; dir "" or "." is the tree's root), and every file their embed
// attributes name, into an overlay map keyed under keyRoot, an absolute path
// that need not exist on disk: each file's path relative to dir is rebased
// under it. A fetched module's [module.SourceLoc] is the expected input, with
// [SyntheticRoot] as keyRoot.
// An empty result is not an error here; the caller decides what an empty
// module means.
func OverlayFromFS(fsys fs.FS, dir, keyRoot string) (map[string][]byte, error) {
	if dir == "" {
		dir = "."
	}
	overlay := map[string][]byte{}
	add := func(p string, data []byte) {
		rel := p
		if dir != "." {
			rel = strings.TrimPrefix(strings.TrimPrefix(p, dir), "/")
		}
		overlay[filepath.Join(keyRoot, filepath.FromSlash(rel))] = data
	}
	err := fs.WalkDir(fsys, dir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), cueSuffix) {
			return nil
		}
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return fmt.Errorf("reading %s: %w", p, err)
		}
		add(p, data)
		for _, name := range embeddedFiles(fsys, p, data) {
			content, err := fs.ReadFile(fsys, name)
			if err != nil {
				return fmt.Errorf("reading %s: %w", name, err)
			}
			add(name, content)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return overlay, nil
}

// embeddedFiles returns the regular files of fsys that the embed attributes of
// the CUE file at p, whose bytes are data, name; p and the results are paths
// of fsys. CUE's embed package decides what an attribute names. A file that
// does not parse, an invalid attribute, and a file or glob that matches nothing
// are left out without an error: the build reads the same attribute and
// reports it with CUE's message and position.
func embeddedFiles(fsys fs.FS, p string, data []byte) []string {
	// Every embed needs the @extern(embed) file attribute, so a file without
	// any @extern is not parsed.
	if !bytes.Contains(data, []byte("@extern")) {
		return nil
	}
	file, err := parser.ParseFile(p, data, parser.ParseComments)
	if err != nil {
		return nil
	}
	// The valid attributes come back beside the errors of the invalid ones.
	embeds, _ := embed.EmbeddedPaths(p, file)
	var names []string
	for _, e := range embeds {
		found, err := e.FindAll(fsys)
		if err != nil {
			continue
		}
		for _, name := range found {
			if info, err := fs.Stat(fsys, name); err == nil && info.Mode().IsRegular() {
				names = append(names, name)
			}
		}
	}
	return names
}

// VolumeRoot returns the absolute path of the directory name directly
// beneath the file-system root: /<name> on Unix and C:\<name> on Windows,
// where C: stands for the current volume (a separator-rooted path without a
// volume is not absolute there, and cue/load refuses an overlay key that is
// not absolute). It is computed once, into a package variable, by each
// caller.
func VolumeRoot(name string) string {
	p := string(filepath.Separator) + name
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}

// CheckRootAbsent refuses when anything exists at root, an in-memory build
// root that must not exist on disk. cue/load serves load.Config.Overlay on
// top of the real filesystem and merges a real directory's entries beneath
// an overlay root into the load, so a stray .cue file there would join the
// build. It returns nil when [os.Lstat] reports the path missing, and an
// error naming role and root when it finds anything (a directory, a file, a
// symlink, even a dangling one). served names what the build serves from
// memory under root, for the message. Any other Lstat failure is wrapped.
func CheckRootAbsent(role, served, root string) error {
	_, err := os.Lstat(root)
	switch {
	case err == nil:
		return fmt.Errorf("%s %s exists on disk; the %s is served from memory under it and the build would read what is there, so remove it", role, root, served)
	case errors.Is(err, fs.ErrNotExist):
		return nil
	default:
		return fmt.Errorf("checking that the %s %s is absent: %w", role, root, err)
	}
}

// SyntheticBase is the directory every [SyntheticRoot] lies under:
// /opm-registry-module on Unix, C:\opm-registry-module on Windows. It is a
// variable only so a test can point it at an existing directory; nothing
// else assigns it.
var SyntheticBase = VolumeRoot("opm-registry-module")

// IsSynthetic reports whether root is a [SyntheticRoot]: a path directly
// under [SyntheticBase]. A root acquired from a directory is a real
// directory and never reports true.
func IsSynthetic(root string) bool {
	return root != "" && filepath.Dir(root) == SyntheticBase
}

// SyntheticRoot returns a deterministic absolute path used as the in-memory
// module root for the overlay. It is derived purely from path@version (no
// randomness, no clock) so the load is reproducible, and is sanitized into a
// single path segment so it never collides with real source on disk. The
// version is canonicalised first, so a bare ("0.0.2") and a v-prefixed
// ("v0.0.2") spelling of the same version give the same root. Nothing exists
// at the root on disk. Because the path is predictable and cue/load merges a
// real directory beneath an overlay root into the load, the registry acquire
// and instance synthesis refuse ([CheckRootAbsent]) when something does.
func SyntheticRoot(modPath, version string) string {
	// "~" stands for "/" and no module path holds it, so opm/errors.Explain
	// reads the module and version back off a position.
	repl := strings.NewReplacer("/", "~", ":", "_")
	safe := repl.Replace(modPath + "@" + modversion.Canonical(version))
	return filepath.Join(SyntheticBase, safe)
}

// ReadFile returns the contents of path inside src: the overlay entry in
// overlay mode, the file on disk otherwise. A file that does not exist in
// either mode is reported with an error wrapping [fs.ErrNotExist], so a
// caller reading an optional file checks absence the same way for both.
func ReadFile(src *module.Source, path string) ([]byte, error) {
	if src == nil || src.Root == "" {
		return nil, errors.New("source carries no module root")
	}
	if src.Overlay != nil {
		entry, ok := src.Overlay[path]
		if !ok {
			return nil, fmt.Errorf("%s: not present in the staged overlay under %s: %w", path, src.Root, fs.ErrNotExist)
		}
		return entry, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return data, nil
}
