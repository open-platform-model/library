package kernel_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/load"
	"cuelang.org/go/mod/modfile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/kernel"
)

// Render-parity harness (enhancement 0019; openspec changes
// library-parity-harness and library-render-cutover). Every case is rendered
// twice from the SAME fixture bytes and the SAME dependency pins: once
// through the kernel's public path (AcquireInstanceFromDir +
// AcquirePlatformFromDir → Render, one build) and once by plain CUE
// unification in one build (testdata/parity/oracle/render.cue). The oracle
// is the reference.
//
// Shipped group: the web_app instance against the published catalogs/opm
// build the opm_platform fixture imports. The case table names transformers
// without a version: the harness builds each id from the catalogs/opm pin in
// testdata/parity/cue.mod/module.cue (the module the oracle builds in), so a
// catalog bump edits only cue.mod files. Probe group
// (parity_probe_test.go): transformers that read #component.#names and
// #moduleInstance. Every case compares the whole rendered value,
// order-sensitively, and carries no expected divergence: with #context
// projected by core (enhancement 0019) there is no runtime-built value left to
// exclude.
//
// Gating applies to the shipped group only, mirroring the flow test: skipped
// under -short and when GHCR is unreachable, and OPM_FLOW_TEST_FORCE=1 makes
// the skip a failure. The probe group is hermetic and never skips.

// parityRuntimeName is the #runtimeName both renderers use. The oracle fixes
// it in testdata/parity/shipped/shipped.cue (`#runtime`).
const parityRuntimeName = "parity"

func TestParity_ShippedCatalog(t *testing.T) {
	if testing.Short() {
		t.Skip("parity harness pulls the catalog + core schema from GHCR; skipping under -short")
	}
	skipUnlessRegistry(t)

	parityDir := filepath.Join(repoLibraryRoot(t), "testdata", "parity")
	registry := flowRegistry()
	t.Setenv("CUE_REGISTRY", registry)
	ctx := context.Background()

	// ── kernel side ──────────────────────────────────────────────────
	// The instance enters by IMPORT on both sides: this is the same package
	// the oracle imports, never a LookupPath+FillPath reconstruction. The
	// platform is its own module (testdata/parity/opm_platform) importing
	// the same published catalog build the parity module pins.
	k := kernel.New(kernel.WithRegistry(registry))

	inst, err := k.AcquireInstanceFromDir(ctx, filepath.Join(parityDir, "instance"))
	require.NoError(t, err, "acquiring the import-authored instance package")
	plat, err := k.AcquirePlatformFromDir(ctx, filepath.Join(parityDir, "opm_platform"))
	require.NoError(t, err, "acquiring the opm_platform fixture copy")

	res, renderErr := k.Render(ctx, kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: parityRuntimeName})

	// ── oracle side ──────────────────────────────────────────────────
	oracle := loadOracle(t, parityDir, "./shipped", registry)

	// ── one catalog build on both sides (an open question of enhancement 0019, executable) ───────
	// The oracle imports the catalog through the parity module's cue.mod;
	// Render resolves it through the platform module's. The two pins must
	// name one build, or the comparison is between two catalogs.
	oracleCatalog, err := oracle.LookupPath(cue.ParsePath("catalogVersion")).String()
	require.NoError(t, err, "the oracle reports the catalog build it resolved")
	pinned := shippedCatalogVersion(t, parityDir)
	require.Equal(t, pinned, oracleCatalog,
		"the oracle's catalog reports %s, the parity module pins %s", oracleCatalog, pinned)
	require.NoError(t, renderErr, "Render must render the parity instance")
	assert.Contains(t, res.Diagnostics.ResolvedVersions, kernel.ResolvedVersion{
		Path:            "opmodel.dev/catalogs/opm@v4",
		ModuleVersion:   "v" + oracleCatalog,
		PlatformVersion: "v" + oracleCatalog,
	}, "the platform module and the parity module must pin the catalog build the oracle resolved")

	// ── demand (single-build-render, "The demand equals the declared
	// contracts of the instance") ─────────────────────────────────────
	wantDemand, err := walkDeclaredContracts(inst)
	require.NoError(t, err)
	assert.Equal(t, wantDemand, res.Diagnostics.RequiredContracts,
		"the build's demand equals the controller walk on the shipped catalog")

	// ── pair sets (spec: "Matched pair sets agree") ──────────────────
	pairs := oraclePairs(t, oracle)
	assertPairSetsAgree(t, res.Diagnostics.Pairs, pairs)

	// ── cases ────────────────────────────────────────────────────────
	cases := resolveShippedCases(shippedCases, pinned)
	assertRowsCoverPairs(t, cases, pairs)
	for _, c := range cases {
		p := kernel.RenderPair{Component: c.Component, Transformer: c.Transformer}
		t.Run(c.Name, func(t *testing.T) {
			assertParity(t, c, kernelRender(res, renderErr, p), oracleRender(oracle, p))
		})
	}
}

// render-parity spec, "The shipped catalog stays discriminated", "The
// discrimination read lives in a test function of its own beside the render
// cases" and "The discrimination assertion is gated as the shipped group is":
// the opm_platform fixture is the one place the library resolves the published
// catalogs/opm build into a #Platform, so it is the one place that build can
// be measured against the comparable-predicate report core derives
// (enhancement 0015; core imports no catalog and cannot check itself).
// A separate function from the shipped render group, gated identically: a
// catalog release that breaks discrimination fails by name under -run, and
// a render-case divergence and a discrimination break never mask each other.
func TestParity_ShippedCatalogDiscriminated(t *testing.T) {
	if testing.Short() {
		t.Skip("parity harness pulls the catalog + core schema from GHCR; skipping under -short")
	}
	skipUnlessRegistry(t)

	registry := flowRegistry()
	t.Setenv("CUE_REGISTRY", registry)

	k := kernel.New(kernel.WithRegistry(registry))
	plat, err := k.AcquirePlatformFromDir(context.Background(),
		filepath.Join(repoLibraryRoot(t), "testdata", "parity", "opm_platform"))
	require.NoError(t, err, "acquiring the opm_platform fixture copy")

	inv, err := plat.Contracts()
	require.NoError(t, err, "reading the contract inventory off the shipped platform")
	require.NotNil(t, inv)

	// Name every row, so the failure attributes the break to the catalog
	// release rather than to a platform that later embeds it.
	rows := make([]string, 0, len(inv.Comparable))
	for _, c := range inv.Comparable {
		rows = append(rows, fmt.Sprintf("%s -> %s over %v", c.Broader, c.Narrower, c.Contracts))
	}
	assert.Empty(t, inv.Comparable,
		"the pinned catalog build ships transformers whose predicates are comparable over a contract it fulfils:\n\t%s",
		strings.Join(rows, "\n\t"))
	assert.True(t, inv.Discriminated, "discriminated is true exactly when comparable is empty")
}

const shippedCatalogPrefix = "opmodel.dev/catalogs/opm/transformers/"

// shippedCatalogVersion is the catalogs/opm build the parity module pins: the
// module the oracle builds in. Bumping the pin is the whole catalog bump.
func shippedCatalogVersion(t *testing.T, parityDir string) string {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(parityDir, "cue.mod", "module.cue"))
	require.NoError(t, err, "reading the parity module's cue.mod")
	mf, err := modfile.Parse(src, "cue.mod/module.cue")
	require.NoError(t, err, "parsing the parity module's cue.mod")
	dep, ok := mf.Deps["opmodel.dev/catalogs/opm@v4"]
	require.True(t, ok, "the parity module pins no opmodel.dev/catalogs/opm@v4")
	return strings.TrimPrefix(dep.Version, "v")
}

// shippedTransformer is the full id of the shipped catalog transformer name
// at the given catalog build.
func shippedTransformer(version, name string) string {
	return shippedCatalogPrefix + name + "@" + version
}

// resolveShippedCases returns a copy of rows whose bare transformer names
// are resolved to full ids at the given catalog build.
func resolveShippedCases(rows []parityCase, version string) []parityCase {
	out := make([]parityCase, len(rows))
	for i, r := range rows {
		r.Transformer = shippedTransformer(version, r.Transformer)
		out[i] = r
	}
	return out
}

// shippedCases is the table for the shipped group, one row per pair the
// oracle matches for the web_app fixture. Transformer holds the bare name;
// resolveShippedCases builds the id at the pinned catalog build. The
// oracle's pair list is asserted to equal this set, so a new pair cannot go
// untested. Every row is structural with no expected divergence (enhancement 0019:
// the table is empty of divergences once the enhancement is implemented).
var shippedCases = []parityCase{
	{
		Name:        "config :: configmap-transformer",
		Instance:    "testdata/parity/instance",
		Component:   "config",
		Transformer: "configmap-transformer",
		Equality:    equalityStructural,
	},
	{
		Name:        "web :: deployment-transformer",
		Instance:    "testdata/parity/instance",
		Component:   "web",
		Transformer: "deployment-transformer",
		Equality:    equalityStructural,
	},
	{
		Name:        "web :: hpa-transformer",
		Instance:    "testdata/parity/instance",
		Component:   "web",
		Transformer: "hpa-transformer",
		Equality:    equalityStructural,
	},
	{
		Name:        "web :: http-route-transformer",
		Instance:    "testdata/parity/instance",
		Component:   "web",
		Transformer: "http-route-transformer",
		Equality:    equalityStructural,
	},
	{
		// The guarded-env component (enhancement 0019): the env MAP assembled from
		// plain fields, a feature-guarded block and a comprehension, folded
		// into the Kubernetes env LIST by the deployment transformer, so any
		// hoisting of comprehension-produced fields reaches rendered bytes.
		Name:        "worker :: deployment-transformer",
		Instance:    "testdata/parity/instance",
		Component:   "worker",
		Transformer: "deployment-transformer",
		Equality:    equalityStructural,
	},
	{
		Name:        "worker :: hpa-transformer",
		Instance:    "testdata/parity/instance",
		Component:   "worker",
		Transformer: "hpa-transformer",
		Equality:    equalityStructural,
	},
	{
		Name:        "web :: service-transformer",
		Instance:    "testdata/parity/instance",
		Component:   "web",
		Transformer: "service-transformer",
		Equality:    equalityStructural,
	},
}

// assertRowsCoverPairs requires the case table and the oracle's pair list to
// name the same (component, transformer) set.
func assertRowsCoverPairs(t *testing.T, rows []parityCase, pairs []kernel.RenderPair) {
	t.Helper()
	rowSet := map[string]bool{}
	for _, r := range rows {
		rowSet[r.Component+" :: "+r.Transformer] = true
	}
	pset := pairSet(pairs)
	for k := range pset {
		assert.Truef(t, rowSet[k], "oracle matched pair %s has no row in the case table", k)
	}
	for k := range rowSet {
		assert.Truef(t, pset[k], "case table row %s is not a pair the oracle matches", k)
	}
}

// loadOracle builds the oracle package at pkg (relative to dir) in its own
// cue.Context with the given registry mapping, and returns the built value.
// A fresh context per oracle keeps the two renderers from sharing anything
// but the fixture bytes.
func loadOracle(t *testing.T, dir, pkg, registry string) cue.Value {
	t.Helper()
	env := append(os.Environ(), "CUE_REGISTRY="+registry)
	insts := load.Instances([]string{pkg}, &load.Config{Dir: dir, Env: env})
	require.Len(t, insts, 1, "oracle package %s", pkg)
	require.NoError(t, insts[0].Err, "loading oracle package %s", pkg)
	v := cuecontext.New().BuildInstance(insts[0])
	require.NoError(t, v.Err(), "building oracle package %s", pkg)
	return v
}

// oraclePairs decodes the oracle's `pairs` list.
func oraclePairs(t *testing.T, oracle cue.Value) []kernel.RenderPair {
	t.Helper()
	var raw []struct {
		Component   string `json:"component"`
		Transformer string `json:"transformer"`
	}
	require.NoError(t, oracle.LookupPath(cue.ParsePath("pairs")).Decode(&raw), "decoding oracle pairs")
	pairs := make([]kernel.RenderPair, 0, len(raw))
	for _, r := range raw {
		pairs = append(pairs, kernel.RenderPair{Component: r.Component, Transformer: r.Transformer})
	}
	sortPairs(pairs)
	return pairs
}

// oracleRender reads the oracle's rendered output for one pair, normalised
// to one value per object the way Render splits a list output.
func oracleRender(oracle cue.Value, p kernel.RenderPair) parityRender {
	key := p.Component + " :: " + p.Transformer
	v := oracle.LookupPath(cue.MakePath(cue.Str("rendered"), cue.Str(key)))
	if !v.Exists() {
		return parityRender{Err: fmt.Errorf("oracle rendered no entry for %q", key)}
	}
	if err := v.Validate(cue.Concrete(true)); err != nil {
		return parityRender{Err: fmt.Errorf("oracle output for %q is not concrete: %w", key, err)}
	}
	// The oracle's side of the compare is the ordered JSON export of each
	// object, the bytes the kernel's Compiled.JSON must equal.
	export := func(o cue.Value) ([]byte, error) { return o.MarshalJSON() }
	switch v.Kind() {
	case cue.StructKind:
		b, err := export(v)
		if err != nil {
			return parityRender{Err: err}
		}
		return parityRender{Objects: [][]byte{b}}
	case cue.ListKind:
		iter, err := v.List()
		if err != nil {
			return parityRender{Err: err}
		}
		var objs [][]byte
		for iter.Next() {
			b, err := export(iter.Value())
			if err != nil {
				return parityRender{Err: err}
			}
			objs = append(objs, b)
		}
		return parityRender{Objects: objs}
	default:
		return parityRender{Err: fmt.Errorf("oracle output for %q has kind %s", key, v.Kind())}
	}
}

// kernelRender selects Render's objects for one pair, in the order Render
// returned them (the build's pair order, then output order). A render error
// is attributed to every pair, because the gate reports refusals as one
// aggregate.
func kernelRender(res *kernel.RenderResult, renderErr error, p kernel.RenderPair) parityRender {
	if renderErr != nil {
		return parityRender{Err: renderErr}
	}
	var objs [][]byte
	for _, c := range res.Compiled {
		if c.Component == p.Component && c.Transformer == p.Transformer {
			objs = append(objs, c.JSON)
		}
	}
	return parityRender{Objects: objs}
}

// assertPairSetsAgree compares Render's matched pairs with the oracle's.
// No exemption exists (enhancement 0019): the always-unify rung is plain unification
// on both sides, so the two sets must be equal.
func assertPairSetsAgree(t *testing.T, kernelPairs, oracle []kernel.RenderPair) {
	t.Helper()
	kset := pairSet(kernelPairs)
	oset := pairSet(oracle)
	var onlyKernel, onlyOracle []string
	for k := range kset {
		if !oset[k] {
			onlyKernel = append(onlyKernel, k)
		}
	}
	for k := range oset {
		if !kset[k] {
			onlyOracle = append(onlyOracle, k)
		}
	}
	sort.Strings(onlyKernel)
	sort.Strings(onlyOracle)
	assert.Emptyf(t, onlyKernel, "pairs Render matched and the oracle did not")
	assert.Emptyf(t, onlyOracle, "pairs the oracle matched and Render did not")
}

func pairSet(ps []kernel.RenderPair) map[string]bool {
	m := make(map[string]bool, len(ps))
	for _, p := range ps {
		m[p.Component+" :: "+p.Transformer] = true
	}
	return m
}

func sortPairs(ps []kernel.RenderPair) {
	sort.Slice(ps, func(i, j int) bool {
		if ps[i].Component != ps[j].Component {
			return ps[i].Component < ps[j].Component
		}
		return ps[i].Transformer < ps[j].Transformer
	})
}
