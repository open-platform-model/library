package kernel

import (
	"errors"
	"slices"
	"sort"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/internal/coregraph"
	"github.com/open-platform-model/library/opm/internal/loader"
	"github.com/open-platform-model/library/opm/internal/modversion"
	"github.com/open-platform-model/library/opm/internal/renderstage"
	"github.com/open-platform-model/library/opm/module"
)

// kernelCore returns the core module the kernel is built on, with its major
// ("opmodel.dev/core@v1"): the major of the kernel's schema release, resolved
// as synthesis resolves it ([Kernel.resolveCoreVersion]).
func (k *Kernel) kernelCore() (string, error) {
	version, err := k.resolveCoreVersion()
	if err != nil {
		return "", err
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
	pins := platformPins(src)

	var mods []oerrors.CoreMajorModule
	for mod, cores := range byModule {
		if !slices.ContainsFunc(cores, func(c string) bool { return c != kernelCore }) {
			continue
		}
		mods = append(mods, oerrors.CoreMajorModule{
			Module:  mod,
			Version: pins[mod],
			Cores:   slices.Clone(cores),
		})
	}
	if len(mods) == 0 {
		return err
	}
	sort.Slice(mods, func(i, j int) bool { return mods[i].Module < mods[j].Module })
	return &oerrors.CoreMajorMismatchError{
		Platform:   root,
		KernelCore: kernelCore,
		Modules:    mods,
		Cause:      err,
	}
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
