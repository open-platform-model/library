package revisions_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/k8s/revisions"
)

const limit = 10

var day = time.Date(2026, time.December, 1, 9, 12, 0, 0, time.UTC)

// shop is a version of an app whose one value is the port.
func shop(number int64, port int) revisions.Revision {
	return revisions.Revision{
		Number: number, ModulePath: "opmodel.dev/modules/web_app@v1", ModuleVersion: "v1.2.0",
		Values:    json.RawMessage(fmt.Sprintf(`{"port":%d}`, port)),
		AppliedAt: day.AddDate(0, 0, int(number)), RenderDigest: fmt.Sprintf("sha256:%d", port),
	}
}

func healthy(r revisions.Revision) revisions.Revision {
	r.HealthyAt = r.AppliedAt.Add(time.Minute)
	return r
}

func withValues(r revisions.Revision, values string) revisions.Revision {
	r.Values = json.RawMessage(values)
	return r
}

// versions is a list with the numbers from..to, each with a port of its own.
func versions(from, to int64, change func(revisions.Revision) revisions.Revision) []revisions.Revision {
	var list []revisions.Revision
	for n := from; n <= to; n++ {
		list = append(list, change(shop(n, 8000+int(n))))
	}
	return list
}

func asTheyAre(r revisions.Revision) revisions.Revision { return r }

func numbers(list []revisions.Revision) []int64 {
	out := []int64{}
	for i := range list {
		out = append(out, list[i].Number)
	}
	return out
}

func TestAdd_AnotherValueIsANewEntry(t *testing.T) {
	before := versions(1, 4, healthy)
	next := shop(0, 8080)
	next.RestoredFrom = 2
	next.Catalogs = []revisions.Catalog{{Path: "opmodel.dev/catalogs/opm@v4", Version: "v4.11.0"}}
	next.Restore = revisions.PackageFields
	next.PackageFields = []string{"Deployment/shop .spec.replicas"}

	got := revisions.Add(before, next, limit)

	require.Len(t, got, 5)
	assert.Equal(t, before, got[:4])
	want := next
	want.Number = 5
	assert.Equal(t, want, got[4])
}

func TestAdd_AnotherModuleIsANewEntry(t *testing.T) {
	for name, change := range map[string]func(*revisions.Revision){
		"version": func(r *revisions.Revision) { r.ModuleVersion = "v1.3.0" },
		"path":    func(r *revisions.Revision) { r.ModulePath = "opmodel.dev/modules/web_shop@v1" },
	} {
		t.Run(name, func(t *testing.T) {
			next := shop(0, 80)
			change(&next)

			got := revisions.Add([]revisions.Revision{shop(1, 80)}, next, limit)

			require.Equal(t, []int64{1, 2}, numbers(got))
			assert.Equal(t, next.ModuleVersion, got[1].ModuleVersion)
			assert.Equal(t, next.ModulePath, got[1].ModulePath)
		})
	}
}

// The number comes from the list, whatever the caller gives.
func TestAdd_Number(t *testing.T) {
	assert.Equal(t, []int64{1}, numbers(revisions.Add(nil, shop(0, 80), limit)))
	assert.Equal(t, []int64{1}, numbers(revisions.Add([]revisions.Revision{}, shop(7, 80), limit)))
	assert.Equal(t, []int64{9, 10}, numbers(revisions.Add([]revisions.Revision{shop(9, 80)}, shop(3, 81), limit)),
		"the entries before were dropped, and their numbers are not used again")
}

func TestAdd_ThereAndBackIsANewEntry(t *testing.T) {
	got := revisions.Add([]revisions.Revision{shop(1, 80), shop(2, 8080)}, shop(0, 80), limit)

	assert.Equal(t, []int64{1, 2, 3}, numbers(got))
}

func TestAdd_NothingChanged(t *testing.T) {
	before := []revisions.Revision{healthy(shop(1, 80)), healthy(shop(2, 8080))}
	again := shop(0, 8080)
	again.AppliedAt = day.AddDate(1, 0, 0)

	assert.Equal(t, before, revisions.Add(before, again, limit))
}

// A newer catalog gives other objects for the same version.
func TestAdd_ANewerCatalogAloneIsNoNewEntry(t *testing.T) {
	newest := healthy(shop(2, 8080))
	newest.RestoredFrom = 1
	newest.Catalogs = []revisions.Catalog{{Path: "opmodel.dev/catalogs/opm@v4", Version: "v4.10.0"}}
	next := shop(0, 8080)
	next.AppliedAt = day.AddDate(1, 0, 0)
	next.RenderDigest = "sha256:newer"
	next.Catalogs = []revisions.Catalog{{Path: "opmodel.dev/catalogs/opm@v4", Version: "v4.11.0"}}

	got := revisions.Add([]revisions.Revision{shop(1, 80), newest}, next, limit)

	want := newest
	want.RenderDigest, want.Catalogs = next.RenderDigest, next.Catalogs
	assert.Equal(t, []revisions.Revision{shop(1, 80), want}, got)
}

func TestAdd_ValuesAreComparedByMeaning(t *testing.T) {
	for name, tc := range map[string]struct {
		had, next string
		same      bool
	}{
		"another order":                {`{"a":1,"b":{"c":2,"d":[1,2]}}`, `{ "b": {"d":[1,2], "c":2}, "a": 1 }`, true},
		"another spelling of a number": {`{"a":1}`, `{"a":1.0}`, true},
		"an exponent":                  {`{"a":1000}`, `{"a":1e3}`, true},
		"another escape":               {`{"a":"<"}`, `{"a":"\u003c"}`, true},
		"no values and an empty block": {``, `{}`, true},
		"an empty block and null":      {`{}`, `null`, true},
		"null and no values":           {`null`, ``, true},
		"large whole numbers":          {`{"a":9007199254740992}`, `{"a":9007199254740993}`, false},
		"null and absent":              {`{"a":1,"b":null}`, `{"a":1}`, false},
		"null and an empty block":      {`{"a":null}`, `{"a":{}}`, false},
		"an empty block and absent":    {`{"a":{}}`, `{}`, false},
		"the order of a list":          {`{"a":[1,2]}`, `{"a":[2,1]}`, false},
		"a number and a text":          {`{"a":1}`, `{"a":"1"}`, false},
		"some values and none":         {`{"a":1}`, ``, false},
	} {
		t.Run(name, func(t *testing.T) {
			for _, pair := range [][2]string{{tc.had, tc.next}, {tc.next, tc.had}} {
				had := withValues(shop(1, 80), pair[0])
				if pair[0] == "" {
					had.Values = nil
				}

				got := revisions.Add([]revisions.Revision{had}, withValues(shop(0, 80), pair[1]), limit)

				want := []int64{1, 2}
				if tc.same {
					want = []int64{1}
				}
				assert.Equal(t, want, numbers(got), "%s, then %s", pair[0], pair[1])
				assert.Equal(t, tc.same, revisions.SameVersion(had, withValues(shop(7, 80), pair[1])), "%s and %s", pair[0], pair[1])
			}
		})
	}
}

func TestAdd_Limit(t *testing.T) {
	another := shop(0, 80)
	failed := func(from, to int64) []revisions.Revision {
		return append([]revisions.Revision{healthy(shop(1, 8001))}, versions(from, to, asTheyAre)...)
	}
	newestHealthy := failed(2, 12)
	newestHealthy = append(newestHealthy, healthy(shop(13, 8013)))
	for name, tc := range map[string]struct {
		list  []revisions.Revision
		next  revisions.Revision
		limit int
		want  []int64
	}{
		"one too many":                       {versions(1, 10, healthy), another, 10, []int64{2, 3, 4, 5, 6, 7, 8, 9, 10, 11}},
		"none too many":                      {versions(1, 9, healthy), another, 10, []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}},
		"many versions that fail":            {failed(2, 11), another, 10, []int64{1, 4, 5, 6, 7, 8, 9, 10, 11, 12}},
		"the newest one is healthy too":      {newestHealthy, shop(0, 8013), 10, []int64{1, 5, 6, 7, 8, 9, 10, 11, 12, 13}},
		"a lower limit for the same version": {versions(1, 10, healthy), shop(0, 8010), 3, []int64{8, 9, 10}},
		"a limit of one":                     {[]revisions.Revision{shop(1, 1), healthy(shop(2, 2)), shop(3, 3)}, another, 1, []int64{2, 4}},
		"a limit of one, none healthy":       {versions(1, 3, asTheyAre), another, 1, []int64{4}},
		"turned off":                         {versions(1, 3, healthy), another, 0, []int64{}},
		"turned off, the same version":       {versions(1, 3, healthy), shop(0, 8003), 0, []int64{}},
		"less than nothing":                  {versions(1, 3, healthy), another, -1, []int64{}},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, numbers(revisions.Add(tc.list, tc.next, tc.limit)))
		})
	}
}

func TestMarkHealthy(t *testing.T) {
	at := day.AddDate(0, 1, 0)

	t.Run("for the first time", func(t *testing.T) {
		got := revisions.MarkHealthy([]revisions.Revision{shop(1, 80), shop(2, 8080)}, at)

		want := shop(2, 8080)
		want.HealthyAt = at
		assert.Equal(t, []revisions.Revision{shop(1, 80), want}, got)
	})
	t.Run("again", func(t *testing.T) {
		list := []revisions.Revision{shop(1, 80), healthy(shop(2, 8080))}

		assert.Equal(t, list, revisions.MarkHealthy(list, at))
	})
	t.Run("nothing remembered", func(t *testing.T) {
		assert.Empty(t, revisions.MarkHealthy(nil, at))
	})
}

// A frontend compares the list it read with the result to see whether there is
// something to write, and works it out again after a refused write.
func TestTheCallerKeepsItsList(t *testing.T) {
	list := func() []revisions.Revision {
		// Room behind the last entry, where an append would write.
		all := append(make([]revisions.Revision, 0, 20), versions(1, 10, asTheyAre)...)
		all[9].Catalogs = []revisions.Catalog{{Path: "opmodel.dev/catalogs/opm@v4", Version: "v4.10.0"}}
		return all
	}
	newerCatalog := shop(0, 8010)
	newerCatalog.RenderDigest = "sha256:newer"
	newerCatalog.Catalogs = []revisions.Catalog{{Path: "opmodel.dev/catalogs/opm@v4", Version: "v4.11.0"}}
	for name, change := range map[string]func([]revisions.Revision) []revisions.Revision{
		"a new entry":     func(l []revisions.Revision) []revisions.Revision { return revisions.Add(l, shop(0, 80), limit) },
		"a newer catalog": func(l []revisions.Revision) []revisions.Revision { return revisions.Add(l, newerCatalog, limit) },
		"a lower limit":   func(l []revisions.Revision) []revisions.Revision { return revisions.Add(l, shop(0, 8010), 3) },
		"seen healthy":    func(l []revisions.Revision) []revisions.Revision { return revisions.MarkHealthy(l, day) },
	} {
		t.Run(name, func(t *testing.T) {
			given := list()

			first := change(given)

			assert.Equal(t, list(), given)
			assert.Equal(t, make([]revisions.Revision, 10), given[10:20], "the memory behind the list")
			assert.NotEqual(t, given, first, "it did something")
			assert.Equal(t, first, change(given), "the same input gives the same list")
		})
	}
}
