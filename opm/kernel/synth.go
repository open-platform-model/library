package kernel

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/internal/corepath"
	"github.com/open-platform-model/library/opm/internal/modversion"
	"github.com/open-platform-model/library/opm/internal/renderstage"
	"github.com/open-platform-model/library/opm/internal/synth"
	"github.com/open-platform-model/library/opm/module"
	"github.com/open-platform-model/library/opm/schema"
)

// InstanceInput is the typed input [Kernel.SynthesizeInstance] takes. Module,
// Name and Namespace are required; the rest are optional and are filled into
// the instance only when present, so an empty field never displaces a
// schema-derived one.
//
// It carries no schema cache and no [*cue.Context]: the Kernel owns the
// schema cache, synthesis builds in a context it creates for the call, and
// the registry mapping is the Kernel's [WithRegistry].
type InstanceInput struct {
	// Module is the source #Module the instance deploys. Required, and it
	// MUST carry its staged source — acquire it with
	// [Kernel.AcquireModuleFromRegistry] or [Kernel.AcquireModuleFromDir].
	// Its metadata.modulePath / metadata.version identify the module the
	// synthesized package imports; because that import resolves to the
	// module's ROOT package, a module acquired from a subdirectory is
	// refused.
	Module *module.Module

	// Name is the instance name (metadata.name). Required. It must satisfy
	// the schema's #NameType regex; a violation surfaces as a CUE
	// unification error from the synthesized build.
	Name string

	// Namespace is the target namespace (metadata.namespace). Required.
	Namespace string

	// Values are the configuration sources, in stack order — the same
	// [Source] type [Kernel.ValidateConfigDetailed] and
	// [Kernel.AcquireInstanceFromDir] take. They are compiled in the call's
	// own context, unified, rendered into the synthesized package's values
	// file so the merge is the schema's own values unification in CUE, and
	// checked against the module's #config at their own positions after the
	// build.
	//
	// Empty means "no values supplied": the values path is left unfilled and
	// the concreteness check then fails. Values that leave a required #config
	// value unset are refused, whether or not a component reads it.
	// Synthesis NEVER falls back to Module.debugValues; layering a
	// debug-values overlay is frontend policy.
	Values []Source

	// Labels and Annotations layer over the schema's stamped
	// module-instance.opmodel.dev/{name,uuid} labels. CUE unification merges
	// caller-supplied entries with schema-stamped ones; caller-supplied keys
	// MUST NOT collide with the schema's reserved keys.
	Labels      map[string]string
	Annotations map[string]string
}

// SynthesizeInstance builds a [*module.Instance] from typed in-memory inputs.
// It is the entry point for a caller that holds a Module and needs a fully
// validated instance, mirroring [Kernel.AcquireInstanceFromDir] for a
// directory-based CUE package; the module it takes comes from
// [Kernel.AcquireModuleFromRegistry] or [Kernel.AcquireModuleFromDir].
//
// The method stages a package importing the module inside the module's own
// staged source tree, renders the unified in.Values into it, and builds it
// once so CUE derives uuid, components, auto-secrets and standard labels and
// performs the values merge against the module's #config. It then checks the
// values sources against #config at their own positions — so a violation is
// reported with the source's Origin rather than the rendered values file —
// asserts concreteness on the whole built spec and on the instance's values
// unified with the module's #config, and decodes instance metadata. The second
// concreteness check refuses a required #config value the values leave unset
// even when no component reads it. The two checks give one refusal: when a
// required value is unset it holds findings at the path `values.<field>`
// only, one for every such value, whether or not a component reads it; the
// findings of the built spec outside `values` (the component fields that read
// an unset value, and any defect of the module's own) are left out until the
// values are complete. No additional values source is consulted.
//
// A values conflict at a path a component consumes fails the build itself.
// When the build fails and in.Values carry values, the failure is attributed
// to the sources the way [Kernel.AcquireInstanceFromDir] attributes it: the
// package is built again in the call's context without the rendered values
// file, and the values already compiled are checked against that build's
// #config without requiring concreteness (concreteness is enforced on a
// build that succeeds). A values error is returned framed
// `instance "<name>": …` at the sources' own positions; in every other case
// (no values, the values-free build fails too, or the values are clean) the
// build error is returned unchanged.
//
// The synthesized package imports core at the major of the kernel's schema
// release: read from the configured [schema.OCILoader] when it pins an exact
// release (the default), with no schema load, and resolved through the
// kernel's schema cache when the loader pins no exact release (a bare-major
// OCILoader, or any other [schema.Loader]). The release the import
// resolves to inside the build is the one the module's own cue.mod pins.
// A module whose dependency list holds no core at that major fails the
// build; when the failure is an import that no module provides, the error
// wraps a [*oerrors.ModuleCoreMissingError] that names the core path of the
// kernel and the core paths the module lists, so the module must list core at
// the kernel's major, directly or through a catalog built on it. Another
// failure of the build keeps its own error.
//
// The build runs in a [cue.Context] created for the call and reads only the
// module's Metadata and Source, never its Package, so a module acquired by
// another Kernel is a valid input. The returned instance carries
// [module.Instance.Source]: the staged tree the build evaluated, in overlay
// mode, with Pkg naming the reserved instance subdirectory inside the
// module's staged root; Instance.Package keeps the call's context alive for
// as long as the caller holds the instance.
//
// A missing required input fails before any build runs, wrapping the matching
// sentinel from opm/errors ([oerrors.ErrMissingModule],
// [oerrors.ErrMissingName], [oerrors.ErrMissingNamespace]); a module with no
// staged source wraps [oerrors.ErrMissingSource]; a module acquired from a
// subdirectory of its CUE module fails stating the root-package requirement.
func (k *Kernel) SynthesizeInstance(ctx context.Context, in InstanceInput) (*module.Instance, error) {
	if in.Module == nil {
		return nil, fmt.Errorf("Kernel.SynthesizeInstance: %w", oerrors.ErrMissingModule)
	}
	if in.Name == "" {
		return nil, fmt.Errorf("Kernel.SynthesizeInstance: %w", oerrors.ErrMissingName)
	}
	if in.Namespace == "" {
		return nil, fmt.Errorf("Kernel.SynthesizeInstance: %w", oerrors.ErrMissingNamespace)
	}
	if !in.Module.HasSource() {
		return nil, fmt.Errorf("Kernel.SynthesizeInstance: %w", oerrors.ErrMissingSource)
	}
	// The synthesized package imports the module by its metadata.modulePath,
	// which resolves to the module's ROOT package; a module acquired from a
	// subdirectory (Source.Pkg non-empty, only Kernel.AcquireModuleFromDir
	// produces one) would import a package the build cannot reach. Refuse
	// before any build runs.
	if in.Module.Source.Pkg != "" {
		return nil, fmt.Errorf("Kernel.SynthesizeInstance: module was acquired from the subdirectory %q of its CUE module; a synthesizable module is its module's root package, because the synthesized instance imports it by module path", in.Module.Source.Pkg)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	coreVersion, err := k.resolveCoreVersion()
	if err != nil {
		return nil, fmt.Errorf("Kernel.SynthesizeInstance: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	cueCtx := cuecontext.New()
	opts := k.loadOptions()
	compiled, merged, err := mergeSources(cueCtx, in.Values, opts)
	if err != nil {
		// Two sources that differ are refused before anything is built.
		// Build without values for the module's #config, so that the
		// refusal can say what the field takes.
		mark := valuesMark{sources: in.Values}
		if values, cErr := compileSources(cueCtx, in.Values, opts); cErr == nil {
			bare := synth.Input{
				Module: in.Module, Name: in.Name, Namespace: in.Namespace,
				Labels: in.Labels, Annotations: in.Annotations, Load: opts,
			}
			if spec, _, bErr := synth.Instance(cueCtx, coreVersion, bare); bErr == nil {
				mark.schema, mark.users = configOf(spec), values
			}
		}
		return nil, markValues(mark, fmt.Errorf("Kernel.SynthesizeInstance: %w", err))
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	input := synth.Input{
		Module:      in.Module,
		Name:        in.Name,
		Namespace:   in.Namespace,
		Values:      merged,
		Labels:      in.Labels,
		Annotations: in.Annotations,
		Load:        opts,
	}
	spec, src, err := synth.Instance(cueCtx, coreVersion, input)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if err != nil {
		if merged.Exists() {
			// A values conflict a component consumes fails the build itself,
			// positioned in the rendered values file. Build the package again
			// without that file, in this same context, and check the values
			// the merge compiled against its #config, the way
			// Kernel.AcquireInstanceFromDir checks them against its package
			// as authored. The schema comes from this call's own build, never
			// from the module's Package.
			input.Values = cue.Value{}
			if rebuilt, _, rErr := synth.Instance(cueCtx, coreVersion, input); rErr == nil {
				if vErr := valuesConflict(rebuilt, compiled); vErr != nil {
					return nil, markValues(valuesMark{schema: configOf(rebuilt), users: compiled, sources: in.Values},
						fmt.Errorf("Kernel.SynthesizeInstance: instance %q: %w", in.Name, vErr))
				}
			}
		}
		err = explainMissingCore(in.Module, coreVersion, err)
		return nil, fmt.Errorf("Kernel.SynthesizeInstance: %w", err)
	}

	// The build merged the sources into `values`; check the values the merge
	// compiled against the module's #config the way layered validation does,
	// so a type or constraint violation is reported at the source's own
	// positions. This is the same pass Kernel.AcquireInstanceFromDir runs over
	// its extra values; concreteness of the whole instance is enforced by
	// processInstance afterwards.
	configSchema := spec.LookupPath(schema.Module).LookupPath(corepath.Config)
	if vErr := validateCompiled(configSchema, compiled, false); vErr != nil {
		return nil, markValues(valuesMark{schema: configSchema, users: compiled, sources: in.Values},
			fmt.Errorf("Kernel.SynthesizeInstance: instance %q: %w", bestEffortInstanceName(spec), vErr))
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// synth.Instance bakes the merged values into the single build (as
	// values.cue), so the spec already carries them — exactly like an authored
	// instance.cue package. processInstance checks concreteness (of the spec,
	// and of the values against #config) and decodes metadata, the same way it
	// processes a directory-acquired instance whose values live in the
	// package.
	inst, err := processInstance(spec)
	if err != nil {
		return nil, markValues(valuesMark{schema: configSchema, users: compiled, sources: in.Values, instance: true},
			fmt.Errorf("Kernel.SynthesizeInstance: %w", err))
	}
	// Stamp the staged tree synth built (the module's cloned overlay plus the
	// synthesized instance package under its reserved subdirectory) so a
	// follow-on build can import the instance as a package.
	inst.Source = src
	return inst, nil
}

// explainMissingCore returns err wrapped in a [*oerrors.ModuleCoreMissingError]
// when the failed build is an import that no module provides and the module
// file of the source lists no core at the major of coreVersion. It returns err
// unchanged in every other case, also when the module file cannot be read.
func explainMissingCore(mod *module.Module, coreVersion string, err error) error {
	var res *oerrors.ResolutionError
	if !errors.As(err, &res) || res.Kind != oerrors.ResolutionImportUnprovided {
		return err
	}
	mf, rErr := renderstage.ReadModFile(mod.Source)
	if rErr != nil {
		return err
	}
	core := modversion.CoreModule + "@" + modversion.Major(coreVersion)
	if _, ok := mf.Deps[core]; ok {
		return err
	}
	var listed []string
	for path := range mf.Deps {
		if strings.HasPrefix(path, modversion.CoreModule+"@") {
			listed = append(listed, path)
		}
	}
	sort.Strings(listed)
	return &oerrors.ModuleCoreMissingError{Module: mf.Module, Core: core, Listed: listed, Err: err}
}

// resolveCoreVersion returns the core release whose major the synthesized
// package imports core at. A kernel whose loader pins an exact release (the
// default, [schema.DefaultSchemaModule]) reads it off the pin with no schema
// load; a bare-major loader, or any other [schema.Loader], resolves it
// through the schema cache. Only the major reaches the import; the concrete
// version the import resolves to comes from the module's own
// cue.mod/module.cue (enhancement 0019). A core that lacks #ModuleInstance is not
// checked for here: the synth build fails on the import that needs it.
func (k *Kernel) resolveCoreVersion() (string, error) {
	if version, ok := pinnedCoreVersion(k.schemaCache.Loader); ok {
		return version, nil
	}
	if _, err := k.schemaCache.Get(); err != nil {
		return "", fmt.Errorf("loading schema: %w", err)
	}
	version := k.schemaCache.ResolvedVersion()
	if version == "" {
		return "", fmt.Errorf("%w: resolved core schema version unavailable, cannot derive synth core import major", oerrors.ErrSchemaUnavailable)
	}
	return version, nil
}

// pinnedCoreVersion reports the release an [schema.OCILoader] pins, by value
// or by pointer; any other loader pins nothing.
func pinnedCoreVersion(l schema.Loader) (string, bool) {
	switch oci := l.(type) {
	case schema.OCILoader:
		return oci.PinnedVersion()
	case *schema.OCILoader:
		if oci == nil {
			return "", false
		}
		return oci.PinnedVersion()
	}
	return "", false
}
