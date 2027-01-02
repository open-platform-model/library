package revisions_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/k8s/revisions"
)

const memoryLimit = `Deployment/shop .spec.template.spec.containers[name="web"].resources.limits.memory`

// checked is a version after the check whether the record alone can build it.
func checked(r revisions.Revision, restore revisions.Restore, fields ...string) revisions.Revision {
	r.Restore, r.PackageFields = restore, fields
	return r
}

// limited is a version of shop on port 80 whose files also set a memory limit,
// which shows in the digest and nowhere else.
func limited(number int64, memory string) revisions.Revision {
	return checked(rendered(shop(number, 80), "sha256:"+memory), revisions.PackageFields, memoryLimit)
}

// fromFolder is the same with a module from a folder, whose content shows in the
// digest and nowhere else.
func fromFolder(number int64, content string) revisions.Revision {
	return checked(rendered(shop(number, 80), "sha256:"+content), revisions.LocalModule)
}

func exactly(number int64, port int) revisions.Revision {
	return checked(shop(number, port), revisions.Exact)
}

func TestSameVersion_WhatOnlyTheFilesChange(t *testing.T) {
	otherValue := limited(0, "64Mi")
	otherValue.Values = shop(0, 81).Values
	otherRelease := limited(0, "64Mi")
	otherRelease.ModuleVersion = "v1.3.0"

	for name, tc := range map[string]struct {
		a, b revisions.Revision
		want bool
	}{
		"the same limit":                      {limited(1, "64Mi"), limited(0, "64Mi"), true},
		"another limit":                       {limited(1, "64Mi"), limited(0, "1Mi"), false},
		"no limit before":                     {exactly(1, 80), limited(0, "64Mi"), false},
		"no limit before, never checked":      {shop(1, 80), limited(0, "64Mi"), false},
		"the same objects, never checked":     {rendered(shop(1, 80), "sha256:64Mi"), limited(0, "64Mi"), true},
		"the same folder":                     {fromFolder(1, "a"), fromFolder(0, "a"), true},
		"a changed folder":                    {fromFolder(1, "a"), fromFolder(0, "b"), false},
		"a folder in place of the registry":   {exactly(1, 80), fromFolder(0, "a"), false},
		"a limit, and no digest on both":      {rendered(limited(1, ""), ""), rendered(limited(0, ""), ""), false},
		"the same objects from another value": {limited(1, "64Mi"), otherValue, false},
		"the same objects, another release":   {limited(1, "64Mi"), otherRelease, false},

		// Without such fields a newer catalog makes no new version.
		"a newer catalog":                {exactly(1, 80), rendered(exactly(0, 80), "sha256:newer"), true},
		"a newer catalog, never checked": {shop(1, 80), rendered(shop(0, 80), "sha256:newer"), true},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, revisions.SameVersion(tc.a, tc.b))
			assert.Equal(t, tc.want, revisions.SameVersion(tc.b, tc.a), "the other way round")
		})
	}
}

func TestAdd_WhatOnlyTheFilesChangeIsANewEntry(t *testing.T) {
	for name, tc := range map[string]struct{ newest, next revisions.Revision }{
		"a limit is added":                  {healthy(exactly(1, 80)), limited(0, "64Mi")},
		"another limit":                     {healthy(limited(1, "64Mi")), limited(0, "1Mi")},
		"the limit is gone":                 {healthy(limited(1, "64Mi")), exactly(0, 80)},
		"a changed folder":                  {healthy(fromFolder(1, "a")), fromFolder(0, "b")},
		"a folder in place of the registry": {healthy(exactly(1, 80)), fromFolder(0, "a")},
	} {
		t.Run(name, func(t *testing.T) {
			got := revisions.Add([]revisions.Revision{tc.newest}, tc.next, limit)

			want := tc.next
			want.Number = 2
			assert.Equal(t, []revisions.Revision{tc.newest, want}, got)
		})
	}
}

func TestAdd_TheSameFilesAgain(t *testing.T) {
	for name, newest := range map[string]revisions.Revision{
		"a limit": healthy(limited(1, "64Mi")), "a folder": healthy(fromFolder(1, "a")),
	} {
		for check, next := range map[string]revisions.Revision{"checked": newest, "not checked": checked(newest, "")} {
			t.Run(name+", "+check, func(t *testing.T) {
				next.Number, next.AppliedAt = 0, day.AddDate(1, 0, 0)

				assert.Equal(t, []revisions.Revision{newest}, revisions.Add([]revisions.Revision{newest}, next, limit))
			})
		}
	}
}

func TestAdd_TheSameVersionTakesTheCheck(t *testing.T) {
	const newer = "sha256:newer"
	tooLarge := checked(shop(1, 80), revisions.TooLarge)
	tooLarge.Values = nil

	for name, tc := range map[string]struct {
		newest, next revisions.Revision
		restore      revisions.Restore
		fields       []string
	}{
		"checked later, a limit":  {rendered(shop(1, 80), "sha256:64Mi"), limited(0, "64Mi"), revisions.PackageFields, []string{memoryLimit}},
		"checked later, a folder": {rendered(shop(1, 80), "sha256:a"), fromFolder(0, "a"), revisions.LocalModule, nil},
		"checked later, exact":    {shop(1, 80), exactly(0, 80), revisions.Exact, nil},
		"checked later, with a newer catalog": {
			shop(1, 80), rendered(exactly(0, 80), newer), revisions.Exact, nil},
		"not checked this time": {exactly(1, 80), shop(0, 80), revisions.Exact, nil},
		"not checked this time, with a newer catalog": {
			exactly(1, 80), rendered(shop(0, 80), newer), "", nil},
		"checked again, with a newer catalog": {
			exactly(1, 80), rendered(exactly(0, 80), newer), revisions.Exact, nil},
		"the registry has the module now": {
			fromFolder(1, "80"), rendered(exactly(0, 80), "sha256:80"), revisions.Exact, nil},
		"the values are not kept": {tooLarge, checked(shop(0, 80), revisions.PackageFields, memoryLimit), revisions.TooLarge, nil},
	} {
		t.Run(name, func(t *testing.T) {
			tc.newest = healthy(tc.newest)

			got := revisions.Add([]revisions.Revision{tc.newest}, tc.next, limit)

			want := checked(tc.newest, tc.restore, tc.fields...)
			want.RenderDigest = tc.next.RenderDigest
			assert.Equal(t, []revisions.Revision{want}, got)
		})
	}
}

// The good version must neither be overwritten by the broken one nor be passed
// over as the one that runs.
func TestLastHealthy_WhatOnlyTheFilesChange(t *testing.T) {
	for name, tc := range map[string]struct {
		list    []revisions.Revision
		want    int64 // 0: none
		skipped []int64
	}{
		"back from a limit": {[]revisions.Revision{healthy(exactly(1, 80)), limited(2, "1Mi")}, 1, []int64{}},
		"back from a limit that looks healthy": {
			[]revisions.Revision{healthy(exactly(1, 80)), healthy(limited(2, "1Mi"))}, 1, []int64{}},
		"back to another limit": {
			[]revisions.Revision{healthy(limited(1, "64Mi")), limited(2, "1Mi")}, 1, []int64{}},
		"back from a folder": {
			[]revisions.Revision{healthy(exactly(1, 80)), fromFolder(2, "a")}, 1, []int64{}},
		"the same limit runs again": {
			[]revisions.Revision{healthy(exactly(1, 80)), healthy(limited(2, "64Mi")), shop(3, 81), limited(4, "64Mi")}, 1, []int64{3, 2}},
		"a limit that was left": {
			[]revisions.Revision{healthy(exactly(1, 79)), healthy(limited(2, "1Mi")), back(exactly(3, 79), 1), shop(4, 81)}, 1, []int64{3, 2}},
		"another limit than the one that was left": {
			[]revisions.Revision{healthy(limited(1, "64Mi")), healthy(limited(2, "1Mi")), back(exactly(3, 79), 1)}, 1, []int64{2}},
	} {
		t.Run(name, func(t *testing.T) {
			target, skipped, ok := revisions.LastHealthy(tc.list)

			assert.Equal(t, tc.want != 0, ok)
			assert.Equal(t, tc.want, target.Number)
			assert.Equal(t, tc.skipped, numbers(skipped))
		})
	}
}

// Many limits that break the app do not push the good version out.
func TestAdd_KeepsTheHealthyVersionBesideManyLimits(t *testing.T) {
	list := []revisions.Revision{healthy(exactly(1, 80))}
	for _, memory := range []string{"1Mi", "2Mi", "3Mi", "4Mi"} {
		list = revisions.Add(list, limited(0, memory), 3)
	}

	require.Equal(t, []int64{1, 4, 5}, numbers(list))
}

func TestLeftBehind_WhatOnlyTheFilesChange(t *testing.T) {
	const newer = "sha256:newer"
	from := func(left revisions.Revision) []revisions.Revision {
		return []revisions.Revision{healthy(exactly(1, 79)), healthy(exactly(2, 81)), left, back(exactly(4, 81), 2)}
	}
	// Only the files differ between what runs and what was left.
	sameValues := []revisions.Revision{healthy(exactly(1, 80)), limited(2, "1Mi"), back(healthy(exactly(3, 80)), 1)}

	for name, tc := range map[string]struct {
		list []revisions.Revision
		next revisions.Revision
		want int64 // 0: none
	}{
		"a limit is new in the files":           {from(exactly(3, 80)), limited(0, "64Mi"), 0},
		"a folder in place of the registry":     {from(exactly(3, 80)), fromFolder(0, "a"), 0},
		"a newer catalog, checked":              {from(exactly(3, 80)), rendered(exactly(0, 80), newer), 3},
		"a newer catalog, not checked":          {from(exactly(3, 80)), rendered(shop(0, 80), newer), 3},
		"the same limit":                        {from(limited(3, "1Mi")), limited(0, "1Mi"), 3},
		"the same limit, not checked":           {from(limited(3, "1Mi")), rendered(shop(0, 80), "sha256:1Mi"), 3},
		"another limit":                         {from(limited(3, "1Mi")), limited(0, "64Mi"), 0},
		"the limit is gone":                     {from(limited(3, "1Mi")), exactly(0, 80), 0},
		"the same folder":                       {from(fromFolder(3, "a")), fromFolder(0, "a"), 3},
		"a changed folder":                      {from(fromFolder(3, "a")), fromFolder(0, "b"), 0},
		"the limit that somebody went back for": {sameValues, limited(0, "1Mi"), 2},
		"what runs, without the limit":          {sameValues, exactly(0, 80), 0},
		"another limit beside what runs":        {sameValues, limited(0, "64Mi"), 0},
	} {
		t.Run(name, func(t *testing.T) {
			got, ok := revisions.LeftBehind(tc.list, tc.next)

			assertLeft(t, tc.list, tc.want, got, ok)
		})
	}
}
