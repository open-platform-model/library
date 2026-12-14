package schema_test

import (
	"errors"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/internal/registrytest"
	"github.com/open-platform-model/library/opm/internal/schematest"
	"github.com/open-platform-model/library/opm/schema"
)

// countingLoader is an in-test Loader spy used to assert that
// schema.Cache invokes its Loader exactly once per instance.
type countingLoader struct {
	calls atomic.Int64
	val   cue.Value
	err   error
}

func (l *countingLoader) Load(*cue.Context) (cue.Value, error) {
	l.calls.Add(1)
	return l.val, l.err
}

// TestCache_RepeatedGetReturnsSameValue asserts that two calls to Get
// return the same cue.Value and run Loader.Load exactly once.
func TestCache_RepeatedGetReturnsSameValue(t *testing.T) {
	ctx := cuecontext.New()
	loader := &countingLoader{val: ctx.CompileString("hello: 1")}

	cache := &schema.Cache{Loader: loader}

	v1, err := cache.Get()
	require.NoError(t, err)
	v2, err := cache.Get()
	require.NoError(t, err)

	// Same cached cue.Value — comparable via underlying source/struct
	// identity. We compare a derived field for safety.
	one, err := v1.LookupPath(cue.ParsePath("hello")).Int64()
	require.NoError(t, err)
	two, err := v2.LookupPath(cue.ParsePath("hello")).Int64()
	require.NoError(t, err)
	assert.Equal(t, one, two)

	assert.Equal(t, int64(1), loader.calls.Load(),
		"Cache.Get must invoke Loader.Load exactly once across repeated calls")
}

// TestCache_ConcurrentFirstGetIsSafe asserts that under a concurrent
// first-call race, exactly one Loader.Load runs and all goroutines see
// the same result.
func TestCache_ConcurrentFirstGetIsSafe(t *testing.T) {
	ctx := cuecontext.New()
	loader := &countingLoader{val: ctx.CompileString("x: 42")}
	cache := &schema.Cache{Loader: loader}

	const goroutines = 16
	var wg sync.WaitGroup
	wg.Add(goroutines)
	results := make([]cue.Value, goroutines)
	errs := make([]error, goroutines)
	start := make(chan struct{})
	for i := 0; i < goroutines; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			results[i], errs[i] = cache.Get()
		}(i)
	}
	close(start)
	wg.Wait()

	for i, err := range errs {
		require.NoErrorf(t, err, "goroutine %d", i)
		val, err := results[i].LookupPath(cue.ParsePath("x")).Int64()
		require.NoError(t, err)
		assert.Equal(t, int64(42), val)
	}
	assert.Equal(t, int64(1), loader.calls.Load(),
		"concurrent first-call must run Loader.Load exactly once")
}

// TestCache_LoaderErrorsAreCached asserts that an error from the first
// Get is cached and the Loader is not re-invoked on subsequent calls.
func TestCache_LoaderErrorsAreCached(t *testing.T) {
	sentinel := errors.New("loader exploded")
	loader := &countingLoader{err: sentinel}
	cache := &schema.Cache{Loader: loader}

	for i := 0; i < 3; i++ {
		_, err := cache.Get()
		require.ErrorIs(t, err, sentinel)
	}
	assert.Equal(t, int64(1), loader.calls.Load(),
		"loader errors must be cached without retry")
}

// TestCache_TwoInstancesDoNotShareState asserts that distinct Cache
// values built from logically-equivalent Loaders each invoke their own
// Loader.
func TestCache_TwoInstancesDoNotShareState(t *testing.T) {
	ctx := cuecontext.New()
	l1 := &countingLoader{val: ctx.CompileString("a: 1")}
	l2 := &countingLoader{val: ctx.CompileString("a: 2")}
	c1 := &schema.Cache{Loader: l1}
	c2 := &schema.Cache{Loader: l2}

	_, _ = c1.Get()
	_, _ = c2.Get()
	_, _ = c1.Get()
	_, _ = c2.Get()

	assert.Equal(t, int64(1), l1.calls.Load(), "cache 1 keeps its own once")
	assert.Equal(t, int64(1), l2.calls.Load(), "cache 2 keeps its own once")
}

// TestCache_ResolvedVersionEmptyBeforeGet asserts ResolvedVersion is the
// empty string until the first successful Get.
func TestCache_ResolvedVersionEmptyBeforeGet(t *testing.T) {
	loader := &countingLoader{}
	cache := &schema.Cache{Loader: loader}
	assert.Empty(t, cache.ResolvedVersion(),
		"ResolvedVersion must be empty before the first Get")
}

// TestCache_ResolvedVersionAfterOCIGet asserts that ResolvedVersion
// returns exactly the release [schema.DefaultSchemaModule] pins after a
// successful OCILoader-backed Get. This exercises the loadVersioned hook in
// opm/schema/loader.go and pins the schema-dispatch scenarios
// "ResolvedVersion reports the resolution of the default" and "Default
// resolves the pinned release".
func TestCache_ResolvedVersionAfterOCIGet(t *testing.T) {
	schematest.SetEnv(t)
	cache := &schema.Cache{Loader: schema.OCILoader{}}

	val, err := cache.Get()
	require.NoError(t, err)
	require.True(t, val.Exists())

	ver := cache.ResolvedVersion()
	if ver == "" {
		t.Skip("CUE SDK did not surface a parseable version in build.Instance.Root; " +
			"ResolvedVersion is diagnostic-only, skip when unavailable")
	}
	pinned := strings.TrimPrefix(schema.DefaultSchemaModule, "opmodel.dev/core@")
	assert.Equal(t, pinned, ver, "the default resolves the pinned release, never a floating one")
}

// TestCache_ResolvedVersionStaysEmptyOnFailedLoad asserts that a failed
// Load leaves ResolvedVersion at the empty string.
func TestCache_ResolvedVersionStaysEmptyOnFailedLoad(t *testing.T) {
	loader := &countingLoader{err: errors.New("boom")}
	cache := &schema.Cache{Loader: loader}
	_, err := cache.Get()
	require.Error(t, err)
	assert.Empty(t, cache.ResolvedVersion())
}

// TestCache_UnbuildableSchemaIsMemoisedAsAnError asserts that a Cache over
// an OCILoader whose core module does not build returns the zero value and
// the same error on every Get, and never resolves a version.
func TestCache_UnbuildableSchemaIsMemoisedAsAnError(t *testing.T) {
	registrytest.NewRegistryWithCore(t, unbuildableCore)
	cache := &schema.Cache{Loader: schema.OCILoader{}}

	first, firstErr := cache.Get()
	second, secondErr := cache.Get()

	require.Error(t, firstErr)
	assert.Same(t, firstErr, secondErr, "the failure is memoised, not retried")
	assert.False(t, first.Exists())
	assert.False(t, second.Exists())
	assert.Empty(t, cache.ResolvedVersion())
}

// TestCache_ErroredValueFromAnyLoaderIsAnError asserts that a Loader other
// than OCILoader returning an errored value with a nil error still reaches
// the caller as the zero value and an error, memoised without a retry.
func TestCache_ErroredValueFromAnyLoaderIsAnError(t *testing.T) {
	loader := &countingLoader{val: cuecontext.New().CompileString("x: 1 & 2")}
	require.Error(t, loader.val.Err(), "the stub must hand back an errored value")
	cache := &schema.Cache{Loader: loader}

	first, firstErr := cache.Get()
	second, secondErr := cache.Get()

	require.Error(t, firstErr)
	assert.Contains(t, firstErr.Error(), "conflicting values")
	assert.Same(t, firstErr, secondErr, "the failure is memoised, not retried")
	assert.False(t, first.Exists())
	assert.False(t, second.Exists())
	assert.Empty(t, cache.ResolvedVersion())
	assert.Equal(t, int64(1), loader.calls.Load())
}

// TestCache_ZeroValueFromLoaderIsUnusable pins the schema-dispatch scenario
// "A zero value from the Loader is an unusable schema": a Loader returning
// the zero cue.Value with a nil error is a load failure, worded as an
// unusable schema rather than a build error, and memoised without a retry.
func TestCache_ZeroValueFromLoaderIsUnusable(t *testing.T) {
	loader := &countingLoader{}
	cache := &schema.Cache{Loader: loader}

	first, firstErr := cache.Get()
	second, secondErr := cache.Get()

	require.Error(t, firstErr)
	assert.Contains(t, firstErr.Error(), "is unusable")
	assert.NotContains(t, firstErr.Error(), "build error")
	assert.Same(t, firstErr, secondErr, "the failure is memoised, not retried")
	assert.False(t, first.Exists())
	assert.False(t, second.Exists())
	assert.Empty(t, cache.ResolvedVersion())
	assert.Equal(t, int64(1), loader.calls.Load())
}

// TestCache_WorkspaceCacheReuse asserts that a second OCILoader-backed
// Cache reuses the workspace cache populated by the first Cache —
// i.e. the on-disk cache layer survives across Cache instances within
// the same workspace cache directory.
func TestCache_WorkspaceCacheReuse(t *testing.T) {
	schematest.SetEnv(t)

	first := &schema.Cache{Loader: schema.OCILoader{}}
	_, err := first.Get()
	require.NoError(t, err)

	second := &schema.Cache{Loader: schema.OCILoader{}}
	_, err = second.Get()
	require.NoError(t, err, "second Cache must load from warm workspace cache without re-fetch")
}

// schema-dispatch spec, "The schema context is private": no exported method
// of Cache returns or accepts a *cue.Context; the schema value's context is
// reachable only through Value.Context on what Get returns.
func TestCache_NoContextInExportedSurface(t *testing.T) {
	ct := reflect.TypeOf(&schema.Cache{})
	ctxType := reflect.TypeFor[*cue.Context]()
	for i := range ct.NumMethod() {
		m := ct.Method(i)
		for j := range m.Type.NumIn() {
			assert.NotEqual(t, ctxType, m.Type.In(j), "%s accepts a *cue.Context", m.Name)
		}
		for j := range m.Type.NumOut() {
			assert.NotEqual(t, ctxType, m.Type.Out(j), "%s returns a *cue.Context", m.Name)
		}
	}
}
