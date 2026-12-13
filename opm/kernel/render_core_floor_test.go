package kernel_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/kernel"
	"github.com/open-platform-model/library/opm/platform"
)

// single-build-render spec, "An older-core platform is refused before
// staging" and "An older core raises the typed error": a platform built with
// NewPlatformFromValue from a value whose #contracts carries no providedBy,
// with the Source of the served fixture, is refused by Render with the typed
// core-floor error naming release 1.2.0, before staging anything. Not a
// *RenderError: the build never runs, and no provider count of the kernel's
// own stands in for core's.
func TestRender_OlderCorePlatformRefusedBeforeStaging(t *testing.T) {
	k := newRenderKernel(t)
	plat := handBuiltOlderCorePlatform(t, k)
	inst := acquireRenderInstance(t, k, "instance")

	root := privateTempDir(t)

	res, err := k.Render(context.Background(), kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "rt"})
	require.Error(t, err)
	assert.Nil(t, res)

	var old *oerrors.PlatformCoreTooOldError
	require.True(t, errors.As(err, &old), "the refusal is the typed core-floor error, got: %v", err)
	assert.Equal(t, "render-fixture", old.Platform)
	assert.Equal(t, "providedBy", old.Field)
	assert.Equal(t, "1.2.0", old.Since)
	assert.Equal(t, "1.2.0", old.Require)
	assert.True(t, strings.HasPrefix(err.Error(), "render refused before staging: "), err.Error())
	assert.Contains(t, err.Error(), "re-pin opmodel.dev/core in the platform module to v1.2.0 or later")

	var rerr *kernel.RenderError
	assert.False(t, errors.As(err, &rerr), "the floor refuses before the build, not through the gate")

	assertNoStagingFile(t, root)
}

// olderCorePlatformSrc is a platform value of an older schema, built by
// hand: its #contracts carries every report field but providedBy. No release
// of core major 1 lacks providedBy, so no platform module reaches the floor
// through a build; the value stands in for one.
const olderCorePlatformSrc = `
kind: "Platform"
metadata: name: "render-fixture"
type: "kubernetes"
#contracts: {
	definedBy: {}
	requiredBy: {}
	unfulfilled: []
	overSubscribed: []
	comparable: []
	fulfilled:     true
	routable:      true
	discriminated: true
}
`

// handBuiltOlderCorePlatform builds the older-core platform with
// NewPlatformFromValue and gives it the Source of the served healthy
// platform, so Render reaches its core floor with a stageable platform.
// Construction records the refusal and does not return it, so it succeeds.
func handBuiltOlderCorePlatform(t *testing.T, k *kernel.Kernel) *platform.Platform {
	t.Helper()
	v := cuecontext.New().CompileString(olderCorePlatformSrc)
	require.NoError(t, v.Err())
	plat, err := platform.NewPlatformFromValue(v)
	require.NoError(t, err, "construction records the refusal and does not return it")
	plat.Source = acquireRenderPlatform(t, k, "platform").Source
	return plat
}

// Render and Contracts() refuse the same unnamed older-core platform with
// the same message: both pass the raw metadata name (empty) and the error
// words it as <unnamed>, whether no metadata was decoded or the name is
// empty. The re-pin target is the floor the kernel enforces, release 1.2.0.
// The struct literal is also the pin for platform-artifact "A hand-built
// platform keeps its results": it decodes Package on its first call, and
// Render refuses it with the error its CoreFloor returns.
func TestRender_UnnamedOlderCorePlatformSameMessageAsContracts(t *testing.T) {
	k := newRenderKernel(t)
	acquired := handBuiltOlderCorePlatform(t, k)
	inst := acquireRenderInstance(t, k, "instance")

	for name, md := range map[string]*platform.PlatformMetadata{
		"no metadata": nil,
		"empty name":  {},
	} {
		t.Run(name, func(t *testing.T) {
			plat := &platform.Platform{Metadata: md, Package: acquired.Package, Source: acquired.Source}

			_, renderErr := k.Render(context.Background(), kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "rt"})
			var fromRender *oerrors.PlatformCoreTooOldError
			require.True(t, errors.As(renderErr, &fromRender), "got: %v", renderErr)

			_, contractsErr := plat.Contracts()
			var fromContracts *oerrors.PlatformCoreTooOldError
			require.True(t, errors.As(contractsErr, &fromContracts), "got: %v", contractsErr)

			assert.Equal(t, *fromContracts, *fromRender)
			assert.Equal(t, plat.CoreFloor(), errors.Unwrap(renderErr), "Render refuses with the error CoreFloor returns")
			assert.Empty(t, fromRender.Platform)
			assert.Equal(t, fromContracts.Error(), fromRender.Error())
			assert.Equal(t,
				`platform <unnamed> carries no "providedBy" (core derives it from release 1.2.0 on): re-pin opmodel.dev/core in the platform module to v1.2.0 or later`,
				fromRender.Error())
		})
	}
}

// single-build-render spec, "A platform shared by concurrent renders stays
// race-free": Render's core floor reads the fact the platform recorded at
// construction, not its Package. One acquired platform and one acquired instance are
// shared by several goroutines rendering on one Kernel; every render passes
// the floor and produces the same objects. Run under -race (task test).
func TestRender_SharedPlatformConcurrentRenders(t *testing.T) {
	k := newRenderKernel(t)
	plat := acquireRenderPlatform(t, k, "platform")
	inst := acquireRenderInstance(t, k, "instance")
	ctx := context.Background()

	first, err := k.Render(ctx, kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "rt"})
	require.NoError(t, err)
	want := compiledSummary(t, first.Compiled)
	require.NotEmpty(t, want)

	const n = 8
	got := make([]*kernel.RenderResult, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			got[i], errs[i] = k.Render(ctx, kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "rt"})
		}(i)
	}
	wg.Wait()
	for i := range n {
		require.NoError(t, errs[i], "render %d", i)
		assert.ElementsMatch(t, want, compiledSummary(t, got[i].Compiled), "render %d produces the same objects", i)
	}
}

// single-build-render spec, "A platform shared by concurrent renders stays
// race-free", from the first render: the cold sibling of
// TestRender_SharedPlatformConcurrentRenders. The goroutines render a
// platform and instance that were never rendered before, so they race the
// first reads of the platform's recorded core floor, and theirs are the
// first renders of the test. The expected objects come from a render of a
// separately acquired pair after the race; every acquisition builds into its
// own context, so that baseline touches nothing the shared pair holds. One
// kernel serves both pairs because the render kernel's registry environment
// is per test. Run under -race (task test).
func TestRender_SharedPlatformConcurrentRendersCold(t *testing.T) {
	k := newRenderKernel(t)
	ctx := context.Background()

	plat := acquireRenderPlatform(t, k, "platform")
	inst := acquireRenderInstance(t, k, "instance")

	const n = 8
	got := make([]*kernel.RenderResult, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			got[i], errs[i] = k.Render(ctx, kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "rt"})
		}(i)
	}
	wg.Wait()

	baseline, err := k.Render(ctx, kernel.RenderInput{
		Instance:    acquireRenderInstance(t, k, "instance"),
		Platform:    acquireRenderPlatform(t, k, "platform"),
		RuntimeName: "rt",
	})
	require.NoError(t, err)
	want := compiledSummary(t, baseline.Compiled)
	require.NotEmpty(t, want)
	for i := range n {
		require.NoError(t, errs[i], "render %d", i)
		assert.ElementsMatch(t, want, compiledSummary(t, got[i].Compiled), "render %d produces the same objects", i)
	}
}

// platform-artifact spec, "An older-core platform constructs and is refused
// later": the hand-built older-core platform constructs; Contracts() and
// CoreFloor() return the typed providedBy refusal naming release 1.2.0, and
// Render's unwrapped cause equals CoreFloor()'s.
func TestRender_OlderCorePlatformFloorMatchesCoreFloor(t *testing.T) {
	k := newRenderKernel(t)
	plat := handBuiltOlderCorePlatform(t, k)
	inst := acquireRenderInstance(t, k, "instance")

	inv, contractsErr := plat.Contracts()
	assert.Nil(t, inv)
	var fromContracts *oerrors.PlatformCoreTooOldError
	require.True(t, errors.As(contractsErr, &fromContracts), "got: %v", contractsErr)
	assert.Equal(t, "providedBy", fromContracts.Field)

	floorErr := plat.CoreFloor()
	var fromFloor *oerrors.PlatformCoreTooOldError
	require.True(t, errors.As(floorErr, &fromFloor), "got: %v", floorErr)
	assert.Equal(t, oerrors.PlatformCoreTooOldError{Platform: "render-fixture", Field: "providedBy", Since: "1.2.0", Require: "1.2.0"}, *fromFloor)
	assert.Equal(t, *fromContracts, *fromFloor)

	_, renderErr := k.Render(context.Background(), kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "rt"})
	require.Error(t, renderErr)
	assert.Equal(t, floorErr, errors.Unwrap(renderErr), "Render wraps the error CoreFloor returns")
}

// single-build-render spec, "A render reads no platform Package": an
// acquired current-core platform whose Package is replaced with the zero
// value renders the same objects as the unchanged platform. The floor reads
// the recorded fact, and the build imports the platform from Source.
func TestRender_ReadsNoPlatformPackage(t *testing.T) {
	k := newRenderKernel(t)
	ctx := context.Background()
	inst := acquireRenderInstance(t, k, "instance")

	unchanged := acquireRenderPlatform(t, k, "platform")
	first, err := k.Render(ctx, kernel.RenderInput{Instance: inst, Platform: unchanged, RuntimeName: "rt"})
	require.NoError(t, err)
	want := compiledSummary(t, first.Compiled)
	require.NotEmpty(t, want)

	zeroed := acquireRenderPlatform(t, k, "platform")
	zeroed.Package = cue.Value{}
	got, err := k.Render(ctx, kernel.RenderInput{Instance: inst, Platform: zeroed, RuntimeName: "rt"})
	require.NoError(t, err, "the core floor raises no error on a zero Package")
	assert.ElementsMatch(t, want, compiledSummary(t, got.Compiled))
}
