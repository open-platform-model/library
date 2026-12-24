package kernel

import (
	"github.com/open-platform-model/library/opm/internal/cueenv"
	"github.com/open-platform-model/library/opm/schema"
)

// Kernel is the public anchor type for the OPM runtime. It owns a
// [*schema.Cache] for its lifetime and no build context: every operation
// that evaluates CUE creates its own [cue.Context], builds in it, and lets
// it go when it returns, so the values an operation returns (an artifact's
// Package, for one) keep that operation's runtime alive for exactly as long
// as the caller holds them, and nothing else does.
//
// A single Kernel is safe for concurrent use across its method calls — see
// the package documentation.
//
// The Kernel owns exactly one [*schema.Cache] for its lifetime. Long-
// running consumers (controller, server) keep one Kernel alive for the
// process to reuse the in-process schema cache; constructing a fresh Kernel
// per request pays the schema-fetch cost on every cold disk cache. The CUE
// module cache on disk is shared across Kernels.
//
// A Kernel also owns one registry client: the resolver and the OCI transport
// behind it, built on the first operation that needs it (never by [New])
// from the [WithRegistry] mapping, else the process CUE_REGISTRY, and from
// the registry credentials configuration. Every module load and registry
// fetch of the Kernel's own operations resolves through it: registry and
// directory acquisition, instance synthesis, file-backed values sources and
// the render build. Each operation wraps the client in a module cache of its
// own, over the cache directory CUE_CACHE_DIR names when that operation
// starts, so a fetch failure (a refused connection, an error status, a
// version not yet published, a cancelled context) is never served to a later
// operation, and a change to CUE_CACHE_DIR reaches the next operation. A
// failure to build the client is returned to that operation and the next one
// tries again, and a failed registry call drops the client so the next
// operation builds a fresh one. The mapping and the credentials are
// otherwise read once, when the client is built: a process that changes
// CUE_REGISTRY or rotates a credentials file later keeps the old view until
// a registry call fails or it constructs a new Kernel. The schema cache's
// loader is not part of this: a [schema.OCILoader] is configured on its own
// and keeps its own client, and the opt-in helper tier builds its own.
//
// Every one of these clients limits the wait for a registry: 30 seconds to
// connect, 10 for the TLS handshake and one minute for the response header,
// and no limit on the transfer of a response body. A request that runs into
// a limit fails with an error that names the registry host, says that it
// timed out and classifies as unreachable. A limit that
// [net/http.DefaultTransport] sets is kept in place of the library's, which is
// how a program chooses another one.
type Kernel struct {
	schemaLoader   schema.Loader
	schemaCache    *schema.Cache
	registry       string
	registryClient *cueenv.Registry
}

// Option configures a [Kernel] at construction time. Options compose via
// the functional-options pattern; new options can be added in MINOR
// instances without breaking existing call sites. The provided options
// are [WithSchemaLoader] and [WithRegistry]; the Kernel exposes no
// injection slot that no kernel operation reads.
type Option func(*Kernel)

// New constructs a [Kernel] with default dependencies and applies the
// supplied options. The one default is the schema cache: a fresh
// [*schema.Cache] backed by a [schema.OCILoader] whose Registry is the
// kernel's [WithRegistry] value (empty when the option is absent, which
// resolves [schema.DefaultSchemaModule] against CUE_REGISTRY / CUE_CACHE_DIR
// from the process environment).
//
// Seeding the loader from the registry option is what makes [WithRegistry]
// the ONE mapping every kernel operation resolves through — schema fetch
// included — so a consumer cannot end up rendering against an explicit
// mapping while its schema silently resolves from the process environment.
// An explicit [WithSchemaLoader] still wins, whatever order the options are
// given in: the loader is chosen after every option has been applied.
//
// New never returns nil, creates no [cue.Context], evaluates nothing and
// builds no registry client: the Kernel's one client (see [Kernel]) is built
// on the first operation that needs it. The returned Kernel is safe for
// concurrent use across method calls.
//
// New does NOT trigger a schema load, and on a pinned loader (the default)
// no Kernel method does either: only instance synthesis, platform acquisition
// and the core major check of Render on a loader that pins no exact release
// (a bare-major [schema.OCILoader], or any other [schema.Loader]), or a
// caller's own [schema.Cache.Get], runs the lazy fetch.
func New(opts ...Option) *Kernel {
	k := &Kernel{}
	for _, opt := range opts {
		opt(k)
	}
	// One Cache per Kernel. Options are all applied first, so option order
	// cannot decide the outcome: an explicit WithSchemaLoader wins, and
	// otherwise the default loader carries the kernel's registry mapping
	// (empty falls back to the process environment).
	loader := k.schemaLoader
	if loader == nil {
		loader = schema.OCILoader{Registry: k.registry}
	}
	k.schemaCache = &schema.Cache{Loader: loader}
	// The one registry client, built on its first use, not here.
	k.registryClient = cueenv.NewRegistry(k.registry)
	return k
}

// WithSchemaLoader configures the [schema.Loader] used to populate the
// kernel's [*schema.Cache]. Omitting this option defaults to a
// [schema.OCILoader] carrying the kernel's [WithRegistry] mapping, which
// resolves [schema.DefaultSchemaModule] through it (and through CUE_REGISTRY
// / CUE_CACHE_DIR from the process environment when no mapping was given).
// The option wins over that default regardless of the order the options are
// passed in.
//
// The Kernel wraps the supplied Loader in a fresh Cache; callers cannot
// inject a pre-built Cache. This guarantees one Kernel = one Cache, so
// no two Kernels accidentally share memoization. Multi-Kernel cache
// sharing is intentionally not exposed and may be added later as a
// non-breaking addition.
//
// A nil Loader is ignored (the default OCILoader applies).
func WithSchemaLoader(l schema.Loader) Option {
	return func(k *Kernel) {
		if l != nil {
			k.schemaLoader = l
		}
	}
}

// WithRegistry sets the ONE OCI registry mapping (CUE_REGISTRY syntax, e.g.
// "opmodel.dev=ghcr.io/open-platform-model") every kernel operation uses for
// catalog, module and schema resolution:
//
//   - the render build's catalog imports ([Kernel.Render]);
//   - registry module acquisition ([Kernel.AcquireModuleFromRegistry]);
//   - directory acquisition ([Kernel.AcquireModuleFromDir],
//     [Kernel.AcquirePlatformFromDir], [Kernel.AcquireInstanceFromDir]);
//   - instance synthesis ([Kernel.SynthesizeInstance]);
//   - the compilation of file-backed values sources on every path that
//     accepts [Source] values ([Kernel.ValidateConfigDetailed],
//     [Kernel.AcquireInstanceFromDir] with trailing values,
//     [Kernel.SynthesizeInstance]), so a values file importing a registry
//     module resolves it through this mapping;
//   - the default schema cache (absent [WithSchemaLoader]).
//
// No acquire verb takes a per-call registry override.
//
// Omitting this option (or passing an empty string) inherits CUE_REGISTRY from
// the process environment; the kernel applies no built-in default registry —
// the same stance as the schema loader. The mapping is never written back to
// the process environment; it is plumbed into the load configuration for the
// operation only. Every kernel operation shares one registry client built
// from it; when the mapping and the environment are read is described on
// [Kernel].
func WithRegistry(registry string) Option {
	return func(k *Kernel) {
		k.registry = registry
	}
}

// SchemaCache returns the [*schema.Cache] owned by this Kernel. The same
// pointer is returned for the lifetime of the Kernel; callers MAY hold
// it across operations to ensure cache reuse.
//
// Calling SchemaCache does NOT trigger a schema load. Only the first
// [schema.Cache.Get] invocation contacts CUE; the load is lazy and
// memoized into a context the cache owns and never exposes. A caller that
// must compile a value against the schema (the cli's publish gate does)
// takes the returned value's Context.
//
// Typical use: read [schema.Cache.ResolvedVersion] for diagnostics after a
// load has run. Nothing needs to be passed back in: a kernel whose loader
// pins no exact release (a bare-major [schema.OCILoader], or any other
// [schema.Loader]) resolves the core release for [Kernel.SynthesizeInstance],
// [Kernel.AcquirePlatformFromDir] and [Kernel.Render] through this cache on
// its own, and a pinned kernel (the default) runs no
// load at all, so a consumer that wants the diagnostic calls
// [schema.Cache.Get] itself.
func (k *Kernel) SchemaCache() *schema.Cache {
	return k.schemaCache
}
