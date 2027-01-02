package revisions_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/open-platform-model/library/opm/k8s/revisions"
)

// wentBack is a list in which somebody went back from 3 to 2, and newer came
// after that.
func wentBack(newer ...revisions.Revision) []revisions.Revision {
	return append([]revisions.Revision{healthy(shop(1, 80)), healthy(shop(2, 81)), shop(3, 82), back(healthy(shop(4, 81)), 2)}, newer...)
}

// rendered is a version whose objects are others than its values alone give.
func rendered(r revisions.Revision, digest string) revisions.Revision {
	r.RenderDigest = digest
	return r
}

func TestLeftBehind(t *testing.T) {
	otherRelease, otherModule := shop(0, 82), shop(0, 82)
	otherRelease.ModuleVersion = "v1.3.0"
	otherModule.ModulePath = "opmodel.dev/modules/web_shop@v1"

	for name, tc := range map[string]struct {
		list []revisions.Revision
		next revisions.Revision
		want int64 // 0: none
	}{
		"the version that was left":        {wentBack(), shop(0, 82), 3},
		"the version that came back":       {wentBack(), shop(0, 81), 0},
		"another value":                    {wentBack(), shop(0, 83), 0},
		"another release of the module":    {wentBack(), otherRelease, 0},
		"another module":                   {wentBack(), otherModule, 0},
		"a newer catalog alone":            {wentBack(), rendered(shop(0, 82), "sha256:newer"), 3},
		"another version in between":       {wentBack(shop(5, 83)), shop(0, 82), 3},
		"applied again on purpose":         {wentBack(shop(5, 82), shop(6, 83)), shop(0, 82), 0},
		"it runs again":                    {wentBack(shop(5, 82)), shop(0, 82), 0},
		"an earlier one that nobody left":  {wentBack(), shop(0, 80), 0},
		"applied again and left once more": {wentBack(shop(5, 82), back(shop(6, 81), 2)), shop(0, 82), 5},

		// Whoever brings a version back by its number wants it too.
		"brought back by its number": {wentBack(back(shop(5, 82), 3), shop(6, 83)), shop(0, 82), 0},
		// And what was left then is the version that came back before.
		"a way back that was left": {wentBack(back(shop(5, 82), 3)), shop(0, 81), 4},

		// It was healthy for Kubernetes, and somebody left it all the same.
		"it was seen healthy": {
			[]revisions.Revision{healthy(shop(1, 80)), healthy(shop(2, 81)), back(healthy(shop(3, 80)), 1)}, shop(0, 81), 2},
		// A command that was interrupted while it waited.
		"the way back was never seen healthy": {
			[]revisions.Revision{healthy(shop(1, 80)), shop(2, 81), back(shop(3, 80), 1)}, shop(0, 81), 2},
		"nobody went back":   {versions(1, 4, healthy), shop(0, 8002), 0},
		"nothing remembered": {nil, shop(0, 80), 0},
		"only what runs":     {[]revisions.Revision{shop(1, 80)}, shop(0, 80), 0},
		"only the way back":  {[]revisions.Revision{back(shop(4, 81), 2)}, shop(0, 82), 0},
		"the one after it was dropped": {
			[]revisions.Revision{healthy(shop(1, 80)), back(shop(3, 84), 2), shop(4, 85)}, shop(0, 80), 0},
	} {
		t.Run(name, func(t *testing.T) {
			got, ok := revisions.LeftBehind(tc.list, tc.next)

			assertLeft(t, tc.list, tc.want, got, ok)
		})
	}
}

// assertLeft asserts that the answer is the entry of list with the number want,
// or none when that is 0.
func assertLeft(t *testing.T, list []revisions.Revision, want int64, got revisions.Revision, ok bool) {
	t.Helper()
	assert.Equal(t, want != 0, ok)
	if want == 0 {
		assert.Zero(t, got)
		return
	}
	for _, r := range list {
		if r.Number == want {
			assert.Equal(t, r, got)
		}
	}
}

// What is about to be applied comes from files, and the list from the API
// server, which writes the same values in another way.
func TestLeftBehind_KnowsAVersionByItsMeaning(t *testing.T) {
	list := []revisions.Revision{
		healthy(withValues(shop(1, 0), "")), healthy(withValues(shop(2, 0), `{"a":1,"b":null}`)), back(withValues(shop(3, 0), ""), 1),
	}

	got, ok := revisions.LeftBehind(list, withValues(shop(0, 0), `{"b":null,"a":1.0}`))
	assertLeft(t, list, 2, got, ok)

	got, ok = revisions.LeftBehind(list, withValues(shop(0, 0), `{"a":1}`))
	assertLeft(t, list, 0, got, ok)

	got, ok = revisions.LeftBehind(list, withValues(shop(0, 0), `{}`))
	assertLeft(t, list, 0, got, ok)
}

// A change of such a field shows only in the digest. The values are the same.
func TestLeftBehind_AFieldThatOnlyTheFilesSet(t *testing.T) {
	limited := rendered(shop(3, 82), "sha256:77Mi")
	limited.Restore, limited.PackageFields = revisions.PackageFields, []string{"Deployment/shop .spec.template"}
	list := []revisions.Revision{healthy(shop(1, 80)), healthy(shop(2, 81)), limited, back(shop(4, 81), 2)}

	t.Run("the same files", func(t *testing.T) {
		got, ok := revisions.LeftBehind(list, rendered(shop(0, 82), "sha256:77Mi"))
		assertLeft(t, list, 3, got, ok)
	})
	t.Run("another memory limit", func(t *testing.T) {
		got, ok := revisions.LeftBehind(list, rendered(shop(0, 82), "sha256:99Mi"))
		assertLeft(t, list, 0, got, ok)
	})
}

// Such an entry has no values, so the digest alone says what it was.
func TestLeftBehind_AVersionWithoutItsValues(t *testing.T) {
	large := shop(3, 82)
	large.Values, large.Restore = nil, revisions.TooLarge
	list := []revisions.Revision{healthy(shop(1, 80)), healthy(shop(2, 81)), large, back(shop(4, 81), 2)}

	got, ok := revisions.LeftBehind(list, shop(0, 82))
	assertLeft(t, list, 3, got, ok)

	got, ok = revisions.LeftBehind(list, shop(0, 83))
	assertLeft(t, list, 0, got, ok)
}

func TestLeftBehind_TheCallerKeepsItsList(t *testing.T) {
	given := wentBack(shop(5, 83))

	_, ok := revisions.LeftBehind(given, shop(0, 82))

	assert.True(t, ok)
	assert.Equal(t, wentBack(shop(5, 83)), given)
}
