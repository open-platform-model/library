package loader

import (
	"context"
	"fmt"

	"cuelang.org/go/cue"
	"cuelang.org/go/mod/modconfig"
	"cuelang.org/go/mod/module"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/internal/cueenv"
	"github.com/open-platform-model/library/opm/internal/modversion"
	"github.com/open-platform-model/library/opm/internal/sourcetree"
	opmmodule "github.com/open-platform-model/library/opm/module"
	"github.com/open-platform-model/library/opm/schema"
)

// FetchModule loads a #Module published in an OCI registry: [FetchArtifact]
// with [ModuleSpec], plus the coordinate identity check that is the module
// path's alone ([verifyModuleIdentity], enhancement 0010). It is the registry path's
// single entry for modules, so the check runs for every caller behind it.
//
// Other kinds go through FetchArtifact with their own spec and do NOT get the
// coordinate check: the requirement admitting the catalog kind (ADR-009) names
// only the shape refusal, and a kernel that refuses on something no
// requirement describes is worse than an unchecked coordinate. Generalizing
// the check is its own change.
func FetchModule(ctx context.Context, cueCtx *cue.Context, modPath, version string, opts Options) (cue.Value, *opmmodule.Source, error) {
	// FetchArtifact canonicalises the version itself and keeps the caller's
	// spelling in its parse error; the identity check names the canonical
	// coordinate, the tag that was fetched.
	val, src, err := FetchArtifact(ctx, cueCtx, modPath, version, opts, ModuleSpec)
	if err != nil {
		return cue.Value{}, nil, err
	}
	if err := verifyModuleIdentity(val, modPath, modversion.Canonical(version)); err != nil {
		return cue.Value{}, nil, err
	}
	return val, src, nil
}

// FetchArtifact loads an OPM artifact published in an OCI registry, identified
// by its major-qualified module path (e.g. "example.com/modules/hello@v0") and
// version (e.g. "0.0.2" or "v0.0.2": a bare SemVer is canonicalised to the
// v-prefixed form CUE module versions require, so both spellings fetch the
// same tag and stage under the same synthetic root), gated to the shape spec
// names, and returns the value built in cueCtx together with the staged
// source tree the build used, as the artifact [opmmodule.Source] in overlay
// mode: the deterministic synthetic Root every overlay key sits under, plus
// the Overlay carrying the module's .cue files (its own cue.mod/module.cue
// included) and the files their embed attributes name, nothing else: the set
// cue/load reads. A consumer reuses it to
// build a follow-on package INSIDE the module's own main module — letting the
// module's already-tidied cue.mod/module.cue drive transitive resolution —
// without a second registry fetch (Principle V, CUE-native resolution). The
// returned Overlay is the build's own map; callers that mutate it (e.g. to
// overlay additional files) MUST clone it first.
//
// It fetches the module's source via CUE's native module machinery
// (mod/modconfig) and builds it IN MEMORY AS THE MAIN MODULE through
// [LoadDir]'s overlay mode: the fetched files are the overlay under a
// deterministic synthetic root, so the module's own cue.mod/module.cue
// drives transitive dependency resolution and its kind/metadata are
// evaluated at the package root. No wrapper package is synthesized and no
// temporary directory is written. The synthetic root does not exist on disk;
// because cue/load would read a real directory there into the build, the
// acquire refuses, naming the path and building nothing, when anything
// exists at it.
//
// Because the build IS [LoadDir] — the kernel's one evaluate-and-shape-gate
// routine, the same call directory acquisition makes — the fetched artifact
// is evaluated, shape-gated against spec (its concrete kind and its concrete
// identity fields) and error-wrapped exactly as a directory artifact of that
// kind is, wrapping the shared ErrInvalidPackage / ErrWrongKind /
// ErrMissingRequiredField sentinels. The two acquisition paths differ only in
// where the package files come from. Neither performs full schema validation,
// which remains the kernel's contract.
//
// Everything up to and including the staging reads no kind: fetching and
// unpacking a published CUE module artifact is the same work whatever OPM
// kind its root package declares, which is why one routine serves every kind
// and the kernel holds no second fetch path (ADR-009). spec is the only thing
// that differs between them.
//
// opts carries the load settings ([Options]). With opts.Registry set, the
// fetch and the build after it both resolve through it; the kernel passes
// one operation's registry, so the Kernel's shared client is used and the
// fetch is cached for that operation only. A registry that has an
// Init() error method (a [cueenv.Operation]) is set up before the fetch, and
// its error is reported as a construction failure. With no registry, a
// client is built for the call from opts.Env (the kernel's CUE_REGISTRY
// mapping via [cueenv.Override], nil to read the process environment
// unchanged). Either way a construction failure reads
// `building module registry resolver: <cause>` and is not classified. The
// process environment is never mutated. Parse failures on caller input are
// wrapped rather than panicked.
func FetchArtifact(ctx context.Context, cueCtx *cue.Context, modPath, version string, opts Options, spec ArtifactSpec) (cue.Value, *opmmodule.Source, error) {
	// The parse error names the version as the caller wrote it; everything
	// after it uses the canonical form, which is the tag fetched.
	canonical := modversion.Canonical(version)
	mv, err := module.NewVersion(modPath, canonical)
	if err != nil {
		return cue.Value{}, nil, fmt.Errorf("parsing artifact version %s@%s: %w", modPath, version, err)
	}

	reg := opts.Registry
	if reg == nil {
		built, err := cueenv.ModuleRegistry(modconfig.Config{Env: opts.Env})
		if err != nil {
			return cue.Value{}, nil, fmt.Errorf("building module registry resolver: %w", err)
		}
		reg = built
	} else if setup, ok := reg.(interface{ Init() error }); ok {
		if err := setup.Init(); err != nil {
			return cue.Value{}, nil, fmt.Errorf("building module registry resolver: %w", err)
		}
	}

	// Fetch downloads if necessary and returns the extracted artifact's source
	// location (the modcache returns {FS: OSDirFS(extractDir), Dir: "."}).
	loc, err := reg.Fetch(ctx, mv)
	if err != nil {
		return cue.Value{}, nil, fmt.Errorf("fetching %s %s: %w", spec.Label, mv, classifyFetch(err, mv))
	}
	// A fetch served from the module cache never consults ctx, so this check
	// is what observes a cancellation before the build.
	if err := ctx.Err(); err != nil {
		return cue.Value{}, nil, err
	}

	// Stage the fetched artifact's .cue and embedded files in memory under a deterministic
	// synthetic root. A fetch carrying no .cue file is not an artifact. The
	// root is predictable and cue/load merges a real directory beneath an
	// overlay root into the load, so anything at the root on disk (which
	// nothing in OPM creates) is refused rather than built.
	synthRoot := sourcetree.SyntheticRoot(modPath, canonical)
	if err := sourcetree.CheckRootAbsent("synthetic root", spec.Label, synthRoot); err != nil {
		return cue.Value{}, nil, fmt.Errorf("staging %s %s in overlay: %w", spec.Label, mv, err)
	}
	overlay, err := sourcetree.OverlayFromFS(loc.FS, loc.Dir, synthRoot)
	if err != nil {
		return cue.Value{}, nil, fmt.Errorf("staging %s %s in overlay: %w", spec.Label, mv, err)
	}
	if len(overlay) == 0 {
		return cue.Value{}, nil, fmt.Errorf("staging %s %s in overlay: fetched source has no CUE files: %w", spec.Label, mv, oerrors.ErrInvalidPackage)
	}

	// Build and shape-gate through LoadDir's overlay mode: the staged files
	// enter cue/load as an Overlay under the synthetic root (with FS left
	// nil), NOT through load.Config.FS. The spike confirmed that pinning
	// load.Config.FS to the fetched module's SourceLoc.FS FAILS on transitive
	// deps: the loader then reads ALL source — including deps — only through
	// that one FS, and the module's catalog/core deps live in separate cache
	// directories ("cannot find package opmodel.dev/catalogs/opm/resources").
	// Overlay injects only the target module's files while leaving normal
	// registry/cache dependency resolution intact. Do not "simplify" this to
	// FS-pinning; registry_internal_test.go pins the negative result. The
	// add-registry-module-loader change records the measurement.
	src := &opmmodule.Source{Root: synthRoot, Overlay: overlay}
	val, err := LoadDir(cueCtx, src, opts, spec)
	if err != nil {
		return cue.Value{}, nil, err
	}
	// The build takes no context; a cancellation during it lands here.
	if err := ctx.Err(); err != nil {
		return cue.Value{}, nil, err
	}

	return val, src, nil
}

// verifyModuleIdentity compares the acquired module's declared identity
// against the coordinate it was fetched by (enhancement 0010; the version
// clause too): the
// declared metadata.modulePath must equal the requested major-qualified path
// as a string, and the declared metadata.version must equal the fetched tag
// with the `v` prefix stripped. The shape gate has already guaranteed both
// fields present and concrete (ModuleSpec.RequiredConcreteFields), so
// the check cannot misfire on absence. A mismatch returns a bare
// *oerrors.IdentityError naming both values. Sitting after the gate in
// FetchModule, the registry path's single entry FOR MODULES, the check runs
// for every caller (Kernel.AcquireModuleFromRegistry and the frontends behind
// it): the one implementation of that identity rule (enhancement 0010). It is module-only by decision, not by
// oversight — see FetchModule.
//
// There is no alternative check for a major-free declaration: the core
// schema the library consumes requires the major-suffixed form
// (#ModulePathType), so a modulePath without it cannot equal the fetched
// path and is refused with the same typed error. The kernel verifies; it
// never composes a module address from a parent path and a name.
func verifyModuleIdentity(val cue.Value, modPath, version string) error {
	coordinate := modPath + " " + version

	meta := val.LookupPath(schema.Metadata)
	declaredPath, err := meta.LookupPath(cue.ParsePath("modulePath")).String()
	if err != nil {
		return fmt.Errorf("reading metadata.modulePath of %s: %w", coordinate, err)
	}
	if declaredPath != modPath {
		return &oerrors.IdentityError{
			Field:      "path",
			Declared:   declaredPath,
			Fetched:    modPath,
			Coordinate: coordinate,
		}
	}

	declaredVersion, err := meta.LookupPath(cue.ParsePath("version")).String()
	if err != nil {
		return fmt.Errorf("reading metadata.version of %s: %w", coordinate, err)
	}
	if fetched := modversion.Bare(version); declaredVersion != fetched {
		return &oerrors.IdentityError{
			Field:      "version",
			Declared:   declaredVersion,
			Fetched:    fetched,
			Coordinate: coordinate,
		}
	}

	return nil
}

// classifyFetch classifies a registry fetch failure ([oerrors.Classify]) and,
// when it is a fetch failure, records the coordinate that was fetched: the
// one site that knows it exactly. The message is unchanged.
func classifyFetch(err error, mv module.Version) error {
	classified := oerrors.Classify(err)
	if fe, ok := classified.(*oerrors.FetchError); ok {
		fe.Coordinate = mv.String()
	}
	return classified
}
