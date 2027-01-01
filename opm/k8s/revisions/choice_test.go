package revisions_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/k8s/revisions"
)

// back is a way back to the revision from.
func back(r revisions.Revision, from int64) revisions.Revision {
	r.RestoredFrom = from
	return r
}

func TestLastHealthy(t *testing.T) {
	for name, tc := range map[string]struct {
		list    []revisions.Revision
		want    int64 // 0: none
		skipped []int64
	}{
		"two broken ones after a good one": {
			[]revisions.Revision{healthy(shop(1, 80)), healthy(shop(2, 81)), shop(3, 82), shop(4, 83)}, 2, []int64{3}},
		"the newest one looks healthy": {
			[]revisions.Revision{healthy(shop(1, 80)), healthy(shop(2, 81)), healthy(shop(3, 82))}, 2, []int64{}},
		"many broken ones": {
			append([]revisions.Revision{healthy(shop(1, 80))}, versions(7, 12, asTheyAre)...), 1, []int64{11, 10, 9, 8, 7}},
		"nothing remembered":    {nil, 0, []int64{}},
		"only one version":      {[]revisions.Revision{healthy(shop(1, 80))}, 0, []int64{}},
		"none was seen healthy": {versions(1, 3, asTheyAre), 0, []int64{2, 1}},
		"only the newest one was seen healthy": {
			[]revisions.Revision{shop(1, 80), shop(2, 81), healthy(shop(3, 82))}, 0, []int64{2, 1}},
		"the healthy one runs again": {
			[]revisions.Revision{healthy(shop(1, 80)), shop(2, 81), shop(3, 80)}, 0, []int64{2, 1}},

		// A second way back must not go forward to what was just left.
		"back once more": {
			[]revisions.Revision{healthy(shop(1, 80)), healthy(shop(2, 81)), healthy(shop(3, 82)), back(shop(4, 81), 2)}, 1, []int64{3, 2}},
		"back twice and once more": {
			[]revisions.Revision{healthy(shop(1, 80)), healthy(shop(2, 81)), healthy(shop(3, 82)), back(healthy(shop(4, 81)), 2), back(healthy(shop(5, 80)), 1)},
			0, []int64{4, 3, 2, 1}},
		"a version that was left and applied again": {
			[]revisions.Revision{healthy(shop(1, 80)), healthy(shop(2, 81)), back(healthy(shop(3, 80)), 1), healthy(shop(4, 81)), shop(5, 82)},
			4, []int64{}},
		"applied again, and not seen healthy then": {
			[]revisions.Revision{healthy(shop(1, 80)), healthy(shop(2, 81)), back(shop(3, 80), 1), shop(4, 81), shop(5, 82)}, 2, []int64{4, 3}},
		"applied again, and left again": {
			[]revisions.Revision{healthy(shop(1, 80)), healthy(shop(2, 81)), shop(3, 82), shop(4, 81), back(shop(5, 80), 1), shop(6, 83)},
			1, []int64{5, 4, 3, 2}},
		"the one after it was dropped": {
			[]revisions.Revision{healthy(shop(1, 80)), back(shop(5, 84), 3), shop(6, 85)}, 1, []int64{5}},
	} {
		t.Run(name, func(t *testing.T) {
			target, skipped, ok := revisions.LastHealthy(tc.list)

			assert.Equal(t, tc.want != 0, ok)
			assert.Equal(t, tc.skipped, numbers(skipped), "newest first")
			if tc.want == 0 {
				assert.Zero(t, target)
				return
			}
			for _, r := range tc.list {
				if r.Number == tc.want {
					assert.Equal(t, r, target)
				}
			}
		})
	}
}

// A version is the module, its version and the values, and the list compares
// values by meaning.
func TestLastHealthy_KnowsAVersionByItsMeaning(t *testing.T) {
	left := withValues(healthy(shop(2, 0)), `{"a":1,"b":2}`)
	again := back(withValues(shop(4, 0), `{"b":2.0,"a":1}`), 2)
	other := healthy(shop(1, 80))

	target, _, ok := revisions.LastHealthy([]revisions.Revision{other, left, healthy(shop(3, 82)), again})

	require.True(t, ok)
	assert.Equal(t, other, target)
}

// A frontend has to refuse it, so it must not be passed over without a word.
func TestLastHealthy_AVersionWithoutItsValues(t *testing.T) {
	large := healthy(shop(2, 81))
	large.Values, large.Restore = nil, revisions.TooLarge

	target, skipped, ok := revisions.LastHealthy([]revisions.Revision{healthy(shop(1, 80)), large, shop(3, 82), shop(4, 83)})

	require.True(t, ok)
	assert.Equal(t, large, target)
	assert.Equal(t, []int64{3}, numbers(skipped))
}

func TestLastHealthy_TheCallerKeepsItsList(t *testing.T) {
	list := func() []revisions.Revision {
		return []revisions.Revision{healthy(shop(1, 80)), shop(2, 81), shop(3, 82), shop(4, 83), shop(5, 84)}
	}
	given := list()

	_, skipped, ok := revisions.LastHealthy(given)

	require.True(t, ok)
	assert.Equal(t, []int64{4, 3, 2}, numbers(skipped))
	for i := range skipped {
		skipped[i].Number = 99
	}
	assert.Equal(t, list(), given)
}

// addAll adds each version as it comes.
func addAll(limit int, all ...revisions.Revision) []revisions.Revision {
	var list []revisions.Revision
	for _, r := range all {
		list = revisions.Add(list, r, limit)
	}
	return list
}

func TestAdd_KeepsTheOneToGoBackTo(t *testing.T) {
	// Going back takes 1 and not 2, which was left.
	all := append([]revisions.Revision{healthy(shop(0, 80)), healthy(shop(0, 81)), back(shop(0, 80), 1)}, versions(4, 14, asTheyAre)...)

	t.Run("the later healthy one was left", func(t *testing.T) {
		got := addAll(limit, all...)

		assert.Equal(t, []int64{1, 6, 7, 8, 9, 10, 11, 12, 13, 14}, numbers(got))
		target, _, ok := revisions.LastHealthy(got)
		assert.True(t, ok)
		assert.EqualValues(t, 1, target.Number)
	})
	t.Run("a lower limit", func(t *testing.T) {
		got := revisions.Add(addAll(50, all...), shop(0, 8014), 3)

		assert.Equal(t, []int64{1, 13, 14}, numbers(got))
	})
	t.Run("there is none to go back to", func(t *testing.T) {
		list := addAll(limit, healthy(shop(0, 80)), healthy(shop(0, 81)), back(healthy(shop(0, 80)), 1))
		_, _, ok := revisions.LastHealthy(list)
		require.False(t, ok, "1 runs, and 2 was left")

		assert.Equal(t, []int64{2, 3}, numbers(revisions.Add(list, shop(0, 80), 1)), "the last one that was healthy before it stays")
	})
}

// kib is a version whose values have exactly so many bytes.
func kib(port, size int) revisions.Revision {
	return bytesOf(port, size*1024)
}

func bytesOf(port, size int) revisions.Revision {
	empty := fmt.Sprintf(`{"port":%d,"page":""}`, port)
	return withValues(shop(0, port), strings.TrimSuffix(empty, `"}`)+strings.Repeat("x", size-len(empty))+`"}`)
}

// sizes are the KiB of values that each entry has.
func sizes(list []revisions.Revision) []int {
	out := []int{}
	for i := range list {
		out = append(out, len(list[i].Values)/1024)
	}
	return out
}

func restores(list []revisions.Revision) []revisions.Restore {
	out := []revisions.Restore{}
	for i := range list {
		out = append(out, list[i].Restore)
	}
	return out
}

func TestAdd_ManyLargeVersions(t *testing.T) {
	t.Run("the oldest go", func(t *testing.T) {
		list := addAll(limit, healthy(kib(1, 60)), healthy(kib(2, 60)), healthy(kib(3, 60)), healthy(kib(4, 60)))
		require.Equal(t, []int64{1, 2, 3, 4}, numbers(list))

		got := revisions.Add(list, kib(5, 60), limit)

		assert.Equal(t, []int64{2, 3, 4, 5}, numbers(got))
		assert.Equal(t, []int{60, 60, 60, 60}, sizes(got))
		assert.Equal(t, []revisions.Restore{"", "", "", ""}, restores(got))
	})
	t.Run("the last healthy one stays", func(t *testing.T) {
		got := addAll(limit, healthy(kib(1, 60)), kib(2, 60), kib(3, 60), kib(4, 60), kib(5, 60))

		assert.Equal(t, []int64{1, 3, 4, 5}, numbers(got))
		assert.Equal(t, []int{60, 60, 60, 60}, sizes(got))
	})
	t.Run("one large one takes the place of many small ones", func(t *testing.T) {
		got := addAll(limit, kib(1, 20), kib(2, 20), kib(3, 20), healthy(kib(4, 20)), kib(5, 230))

		assert.Equal(t, []int64{4, 5}, numbers(got))
		assert.Equal(t, []int{20, 230}, sizes(got))
	})
}

// The limit is for all values together, to the byte.
func TestAdd_TheLimitOfTheValues(t *testing.T) {
	const most = 256 * 1024
	for name, tc := range map[string]struct {
		size    int
		restore revisions.Restore
	}{
		"just fits": {most, ""},
		"one more":  {most + 1, revisions.TooLarge},
	} {
		kept := tc.size
		if tc.restore == revisions.TooLarge {
			kept = 0
		}
		t.Run(name, func(t *testing.T) {
			got := revisions.Add(nil, bytesOf(80, tc.size), limit)

			require.Equal(t, []int64{1}, numbers(got))
			assert.Equal(t, kept, len(got[0].Values))
			assert.Equal(t, tc.restore, got[0].Restore)
		})
		t.Run(name+" beside the last healthy one", func(t *testing.T) {
			got := addAll(limit, healthy(kib(1, 100)), bytesOf(80, tc.size-100*1024))

			require.Equal(t, []int64{1, 2}, numbers(got))
			assert.Equal(t, 100*1024, len(got[0].Values), "the one that somebody will want keeps its values")
			assert.Equal(t, max(0, kept-100*1024), len(got[1].Values))
			assert.Equal(t, []revisions.Restore{"", tc.restore}, restores(got))
		})
	}
}

func TestAdd_AVersionThatIsTooLarge(t *testing.T) {
	before := versions(1, 3, healthy)
	next := back(kib(80, 300), 2)
	next.Restore = revisions.Exact
	next.Catalogs = []revisions.Catalog{{Path: "opmodel.dev/catalogs/opm@v4", Version: "v4.11.0"}}

	got := revisions.Add(before, next, limit)

	require.Equal(t, []int64{1, 2, 3, 4}, numbers(got))
	assert.Equal(t, before, got[:3], "without them it would not fit either")
	require.Equal(t, 0, len(got[3].Values))
	assert.Equal(t, 300*1024, len(next.Values), "the caller keeps its values")
	want := next
	want.Number, want.Values, want.Restore = 4, got[3].Values, revisions.TooLarge
	assert.Equal(t, want, got[3])
}

func TestAdd_TwoThatDoNotFitTogether(t *testing.T) {
	got := addAll(limit, healthy(kib(1, 200)), kib(2, 200))

	require.Equal(t, []int64{1, 2}, numbers(got))
	assert.Equal(t, []int{200, 0}, sizes(got))
	assert.Equal(t, []revisions.Restore{"", revisions.TooLarge}, restores(got))
}

func TestAdd_AfterAVersionWithoutItsValues(t *testing.T) {
	large := kib(80, 300)
	list := addAll(limit, healthy(shop(0, 79)), large)
	require.Equal(t, []revisions.Restore{"", revisions.TooLarge}, restores(list))

	t.Run("the same again", func(t *testing.T) {
		got := revisions.Add(list, large, limit)

		require.Equal(t, []int64{1, 2}, numbers(got))
		assert.Equal(t, []int{0, 0}, sizes(got))
		assert.Equal(t, list, got)
	})
	t.Run("another digest", func(t *testing.T) {
		other := kib(81, 300)

		got := revisions.Add(list, other, limit)

		require.Equal(t, []int64{1, 2, 3}, numbers(got))
		assert.Equal(t, revisions.TooLarge, got[2].Restore)
	})
	t.Run("a small one", func(t *testing.T) {
		got := revisions.Add(list, shop(0, 82), limit)

		require.Equal(t, []int64{1, 2, 3}, numbers(got))
		assert.Empty(t, got[2].Restore)
		assert.JSONEq(t, `{"port":82}`, string(got[2].Values))
	})
}

func TestSameVersion_WithoutTheValues(t *testing.T) {
	large := kib(80, 300)
	without := large
	without.Values, without.Restore = nil, revisions.TooLarge
	change := func(do func(*revisions.Revision)) revisions.Revision {
		r := large
		do(&r)
		return r
	}
	noDigest := without
	noDigest.RenderDigest = ""
	for name, tc := range map[string]struct {
		a, b revisions.Revision
		want bool
	}{
		"its values":      {without, large, true},
		"neither has any": {without, without, true},
		"another digest":  {without, change(func(r *revisions.Revision) { r.RenderDigest = "sha256:other" }), false},
		"another version": {without, change(func(r *revisions.Revision) { r.ModuleVersion = "v1.3.0" }), false},
		"another module":  {without, change(func(r *revisions.Revision) { r.ModulePath = "opmodel.dev/modules/web_shop@v1" }), false},
		"no digest":       {noDigest, change(func(r *revisions.Revision) { r.RenderDigest = "" }), false},
		// Somebody who has the values compares them, and a newer catalog gives
		// another digest for the same ones.
		"both have them, and another digest": {large, change(func(r *revisions.Revision) { r.RenderDigest = "sha256:other" }), true},
		"both have them, and one digest":     {large, change(func(r *revisions.Revision) { r.Values = []byte(`{"port":80}`) }), false},
		"really no values, and one digest": {
			change(func(r *revisions.Revision) { r.Values = nil }), change(func(r *revisions.Revision) { r.Values = []byte(`{"port":80}`) }), false},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, revisions.SameVersion(tc.a, tc.b))
			assert.Equal(t, tc.want, revisions.SameVersion(tc.b, tc.a))
		})
	}
}
