package kernel

import (
	"errors"
	"fmt"
	"slices"
	"sort"

	"cuelang.org/go/cue"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/internal/coregraph"
	"github.com/open-platform-model/library/opm/internal/corepath"
	"github.com/open-platform-model/library/opm/internal/loader"
	"github.com/open-platform-model/library/opm/internal/modversion"
	"github.com/open-platform-model/library/opm/internal/renderstage"
	"github.com/open-platform-model/library/opm/module"
	"github.com/open-platform-model/library/opm/schema"
)

// kernelCore returns the core module the kernel is built on, with its major
// ("opmodel.dev/core@v1"): the major of the kernel's schema release, resolved
// as synthesis resolves it ([Kernel.resolveCoreVersion]). A Kernel not built
// by New (the zero value) has no schema cache; its core is the release of
// the default loader, the one New gives with no option.
func (k *Kernel) kernelCore() (string, error) {
	var version string
	if k.schemaCache == nil {
		version, _ = schema.OCILoader{}.PinnedVersion()
	} else {
		v, err := k.resolveCoreVersion()
		if err != nil {
			return "", err
		}
		version = v
	}
	return modversion.CoreModule + "@" + modversion.Major(version), nil
}

// failedBuildCoreMajor explains err, the error of a platform package at src
// that did not acquire. When err is a build error of the loader and a module
// of the loaded package's load graph imports a core module other than the
// kernel's, it returns a [*oerrors.CoreMajorMismatchError] that lists each
// such module and holds err as its cause. Every module of the graph counts,
// since the enable field of a registry entry cannot be read from a failed
// build. In every other case it returns err unchanged: a load or shape-gate
// error, a load graph that cannot be read, a kernel core that cannot be
// resolved, or a graph on the kernel's core alone.
func (k *Kernel) failedBuildCoreMajor(src *module.Source, err error) error {
	var buildErr *loader.BuildError
	if !errors.As(err, &buildErr) {
		return err
	}
	root, byModule, ok := coregraph.InstanceImports(buildErr.Instance)
	if !ok {
		return err
	}
	kernelCore, cErr := k.kernelCore()
	if cErr != nil {
		return err
	}
	mods := offCoreModules(byModule, nil, kernelCore, platformPins(src))
	if len(mods) == 0 {
		return err
	}
	return &oerrors.CoreMajorMismatchError{
		Platform:   root,
		KernelCore: kernelCore,
		Modules:    mods,
		Cause:      err,
	}
}

// builtCoreMajor checks val, the shape-gated value of the platform package
// at src, against the kernel's core major. Acquire runs it on the value it
// built, and Render on the Package of the platform it is given, so the two
// refusals cannot drift apart. The modules that count are the
// platform module and the catalog module of each enabled `#registry` entry,
// each by the core modules that its own packages import, as the load graph of
// val records them. When one of them imports a core module other than the
// kernel's, it returns a [*oerrors.CoreMajorMismatchError] that lists each
// such module, with no cause. It returns nil when every module that counts is
// on the kernel's core major, or when val carries no load graph. When the
// kernel's core release cannot be resolved, it returns that error, so no
// platform passes unchecked.
func (k *Kernel) builtCoreMajor(src *module.Source, val cue.Value) error {
	root, byModule, ok := coregraph.Imports(val)
	if !ok {
		return nil
	}
	counts := map[string]bool{root: true}
	for _, key := range enabledEntries(val) {
		counts[key] = true
	}
	kernelCore, err := k.kernelCore()
	if err != nil {
		return fmt.Errorf("resolving the core major of the kernel: %w", err)
	}
	mods := offCoreModules(byModule, counts, kernelCore, platformPins(src))
	if len(mods) == 0 {
		return nil
	}
	return &oerrors.CoreMajorMismatchError{
		Platform:   root,
		KernelCore: kernelCore,
		Modules:    mods,
	}
}

// offCoreModules lists each module of byModule that imports a core module
// other than kernelCore, sorted by module path, with the version that pins
// gives it. When counts is not nil, only a module that counts holds is read.
func offCoreModules(byModule map[string][]string, counts map[string]bool, kernelCore string, pins map[string]string) []oerrors.CoreMajorModule {
	var mods []oerrors.CoreMajorModule
	for mod, cores := range byModule {
		if counts != nil && !counts[mod] {
			continue
		}
		if !slices.ContainsFunc(cores, func(c string) bool { return c != kernelCore }) {
			continue
		}
		mods = append(mods, oerrors.CoreMajorModule{
			Module:  mod,
			Version: pins[mod],
			Cores:   slices.Clone(cores),
		})
	}
	sort.Slice(mods, func(i, j int) bool { return mods[i].Module < mods[j].Module })
	return mods
}

// enabledEntries returns the key of each `#registry` entry of the platform
// package pkg that is enabled: the module path of its catalog with its major
// ("opmodel.dev/catalogs/opm@v4"), the form a module takes in the load graph.
// An entry counts as enabled unless its `enable` field reads false, so an
// entry whose flag cannot be read is still checked. It reads the package
// value as data and gives nil when the registry cannot be read.
func enabledEntries(pkg cue.Value) []string {
	reg := pkg.LookupPath(corepath.Registry)
	if !reg.Exists() {
		return nil
	}
	entries, err := reg.Fields()
	if err != nil {
		return nil
	}
	var keys []string
	for entries.Next() {
		enabled, err := entries.Value().LookupPath(corepath.RegistryEnable).Bool()
		if err == nil && !enabled {
			continue
		}
		keys = append(keys, entries.Selector().Unquoted())
	}
	return keys
}

// platformPins maps each dependency that the platform module's
// cue.mod/module.cue pins to its version in bare form ("0.3.0"). It gives nil
// when src is nil or the module file cannot be read, so every version is then
// empty.
func platformPins(src *module.Source) map[string]string {
	if src == nil {
		return nil
	}
	mf, err := renderstage.ReadModFile(src)
	if err != nil {
		return nil
	}
	pins := make(map[string]string, len(mf.Deps))
	for path, dep := range mf.Deps {
		if dep.Version != "" {
			pins[path] = modversion.Bare(dep.Version)
		}
	}
	return pins
}
