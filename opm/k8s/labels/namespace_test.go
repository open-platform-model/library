package labels_test

import (
	"maps"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/open-platform-model/library/opm/k8s/labels"
)

// The keys as a user writes them on a Namespace. The tests below use these
// literals and not the constants, so that they hold what stands in the files
// of users.
const (
	suspendKey = "opmodel.dev/suspend"
	pruneKey   = "opmodel.dev/prune"
)

// TestNamespaceMarkKeys pins the two annotation keys of a Namespace. They are
// in the files of users, so a change to one of them breaks those files.
func TestNamespaceMarkKeys(t *testing.T) {
	t.Run("AnnotationSuspend", func(t *testing.T) {
		assert.Equal(t, suspendKey, labels.AnnotationSuspend)
	})
	t.Run("AnnotationPrune", func(t *testing.T) {
		assert.Equal(t, pruneKey, labels.AnnotationPrune)
	})
}

// TestNamespaceMarkValues holds what each written value means for each mark:
// only "true" and "false" are allowed, and any other value suspends or keeps
// and is reported as it was written.
func TestNamespaceMarkValues(t *testing.T) {
	marks := []struct {
		name    string
		key     string
		read    func(map[string]string) labels.NamespaceMark
		careful bool
	}{
		{name: "suspend", key: suspendKey, read: labels.SuspendMark, careful: true},
		{name: "prune", key: pruneKey, read: labels.PruneMark, careful: false},
	}
	allowed := map[string]bool{"true": true, "false": false}
	wrong := []string{
		"", " ", "True", "TRUE", "False", "FALSE", "ture", "yes", "no", "on", "off", "t", "f", "1", "0",
		"true ", " true", "true\n", "false ", " false", "false\n", `"true"`, `"false"`,
	}

	for _, m := range marks {
		for written, value := range allowed {
			t.Run(m.name+"/allowed "+written, func(t *testing.T) {
				got := m.read(map[string]string{m.key: written})
				assert.True(t, got.Set, "the mark is there")
				assert.Equal(t, value, got.Value, "the value counts as written")
				assert.False(t, got.Invalid, "the value is allowed")
				assert.Equal(t, written, got.Written)
			})
		}
		for _, written := range wrong {
			t.Run(m.name+"/wrong "+strconv.Quote(written), func(t *testing.T) {
				got := m.read(map[string]string{m.key: written})
				want := labels.NamespaceMark{Set: true, Value: m.careful, Invalid: true, Written: written}
				assert.Equal(t, want, got)
			})
		}
	}
}

// TestNamespaceMarksAreIndependent holds that each function reads its own
// annotation only, also when the other one is there with an allowed or a wrong
// value.
func TestNamespaceMarksAreIndependent(t *testing.T) {
	yes := labels.NamespaceMark{Set: true, Value: true, Written: "true"}
	no := labels.NamespaceMark{Set: true, Value: false, Written: "false"}
	unset := labels.NamespaceMark{}

	tests := []struct {
		name        string
		annotations map[string]string
		suspend     labels.NamespaceMark
		prune       labels.NamespaceMark
	}{
		{"only suspend", map[string]string{suspendKey: "true"}, yes, unset},
		{"only prune", map[string]string{pruneKey: "true"}, unset, yes},
		{
			"only suspend, wrong value", map[string]string{suspendKey: "ture"},
			labels.NamespaceMark{Set: true, Value: true, Invalid: true, Written: "ture"}, unset,
		},
		{
			"only prune, wrong value", map[string]string{pruneKey: "ture"},
			unset, labels.NamespaceMark{Set: true, Value: false, Invalid: true, Written: "ture"},
		},
		{"suspend true, prune false", map[string]string{suspendKey: "true", pruneKey: "false"}, yes, no},
		{"suspend false, prune true", map[string]string{suspendKey: "false", pruneKey: "true"}, no, yes},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.suspend, labels.SuspendMark(tt.annotations))
			assert.Equal(t, tt.prune, labels.PruneMark(tt.annotations))
		})
	}
}

// TestNamespaceWithoutMarks holds that a namespace without a mark gives the
// zero value, also when a key only looks like one of the two.
func TestNamespaceWithoutMarks(t *testing.T) {
	tests := []struct {
		name        string
		annotations map[string]string
	}{
		{"nil", nil},
		{"empty", map[string]string{}},
		{"other keys", map[string]string{
			"opmodel.dev/adopt":     "true",
			"opmodel.dev/Suspend":   "true",
			"opmodel.dev/suspended": "true",
			"opmodel.dev/pruned":    "true",
			"suspend":               "true",
			"prune":                 "true",
			"example.com/suspend":   "true",
			"example.com/prune":     "true",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, labels.NamespaceMark{}, labels.SuspendMark(tt.annotations))
			assert.Equal(t, labels.NamespaceMark{}, labels.PruneMark(tt.annotations))
		})
	}
}

// TestNamespaceMarksLeaveTheAnnotations holds that reading a mark changes
// nothing in the annotations of the caller, which can belong to a shared cache.
func TestNamespaceMarksLeaveTheAnnotations(t *testing.T) {
	for _, annotations := range []map[string]string{
		{},
		{"example.com/team": "shop"},
		{suspendKey: "true", pruneKey: "false"},
		{suspendKey: " True ", pruneKey: "", "example.com/team": "shop"},
	} {
		before := maps.Clone(annotations)
		labels.SuspendMark(annotations)
		labels.PruneMark(annotations)
		assert.Equal(t, before, annotations)
	}
}
