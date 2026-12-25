package fieldowner_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/open-platform-model/library/opm/k8s/fieldowner"
)

var runtimes = []string{"opm-cli", "opm-controller"}

// served reads an object that an API server of Kubernetes 1.37 answered with,
// managed fields included, after the writes its file name tells.
func served(t *testing.T, name string) *unstructured.Unstructured {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name+".json"))
	require.NoError(t, err)
	obj := &unstructured.Unstructured{}
	require.NoError(t, obj.UnmarshalJSON(raw))
	return obj
}

// without returns the live Deployment as a render that no longer sets
// spec.replicas.
func without(live *unstructured.Unstructured) *unstructured.Unstructured {
	return &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": live.GetAPIVersion(),
		"kind":       live.GetKind(),
		"metadata":   map[string]any{"name": live.GetName(), "namespace": live.GetNamespace()},
		"spec":       map[string]any{},
	}}
}

func TestHandOverReplicas(t *testing.T) {
	applied := served(t, "deployment-applied")

	t.Run("an applied count that the render drops is handed over", func(t *testing.T) {
		before := applied.DeepCopy()
		got, ok := fieldowner.HandOverReplicas(fieldowner.Input{Live: applied, Rendered: without(applied), Managers: runtimes})
		require.True(t, ok)
		assert.Equal(t, fieldowner.ReplicasHandoverManager, got.Manager)
		assert.Equal(t, map[string]any{
			"apiVersion": "apps/v1",
			"kind":       "Deployment",
			"metadata":   map[string]any{"name": "d", "namespace": "default"},
			"spec":       map[string]any{"replicas": int64(5)},
		}, got.Apply.Object)
		assert.Equal(t, before, applied, "the live object is not modified")
	})

	t.Run("a count applied by two runtimes is handed over", func(t *testing.T) {
		live := served(t, "deployment-two-runtimes")
		_, ok := fieldowner.HandOverReplicas(fieldowner.Input{Live: live, Rendered: without(live), Managers: runtimes})
		assert.True(t, ok)
	})

	t.Run("a StatefulSet is handed over too", func(t *testing.T) {
		live := applied.DeepCopy()
		live.SetKind("StatefulSet")
		_, ok := fieldowner.HandOverReplicas(fieldowner.Input{Live: live, Rendered: without(live), Managers: runtimes})
		assert.True(t, ok)
	})

	rendersCount := without(applied)
	require.NoError(t, unstructured.SetNestedField(rendersCount.Object, int64(3), "spec", "replicas"))
	otherName := without(applied)
	otherName.SetName("other")
	daemonSet := applied.DeepCopy()
	daemonSet.SetKind("ReplicaSet")
	deleting := applied.DeepCopy()
	require.NoError(t, unstructured.SetNestedField(deleting.Object, "2026-12-25T00:00:00Z", "metadata", "deletionTimestamp"))
	unrecorded := applied.DeepCopy()
	unrecorded.SetManagedFields(nil)
	handedOver := served(t, "deployment-handed-over")
	autoscaled := served(t, "deployment-autoscaled")

	for _, tt := range []struct {
		name string
		in   fieldowner.Input
	}{
		{"the hand-over already happened", fieldowner.Input{Live: handedOver, Rendered: without(handedOver), Managers: runtimes}},
		{"the hand-over manager is never one of the runtimes", fieldowner.Input{Live: handedOver, Rendered: without(handedOver), Managers: append([]string{fieldowner.ReplicasHandoverManager}, runtimes...)}},
		{"an autoscaler holds the count through the scale subresource", fieldowner.Input{Live: autoscaled, Rendered: without(autoscaled), Managers: runtimes}},
		{"the render sets the count", fieldowner.Input{Live: applied, Rendered: rendersCount, Managers: runtimes}},
		{"no runtime of ours applied the count", fieldowner.Input{Live: applied, Rendered: without(applied), Managers: []string{"helm"}}},
		{"the managed fields are absent", fieldowner.Input{Live: unrecorded, Rendered: without(applied), Managers: runtimes}},
		{"another object is rendered", fieldowner.Input{Live: applied, Rendered: otherName, Managers: runtimes}},
		{"another kind has replicas", fieldowner.Input{Live: daemonSet, Rendered: without(daemonSet), Managers: runtimes}},
		{"the object is being deleted", fieldowner.Input{Live: deleting, Rendered: without(applied), Managers: runtimes}},
		{"the object does not exist", fieldowner.Input{Rendered: without(applied), Managers: runtimes}},
		{"nothing is rendered", fieldowner.Input{Live: applied, Managers: runtimes}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := fieldowner.HandOverReplicas(tt.in)
			assert.False(t, ok)
			assert.Zero(t, got)
		})
	}
}

// secret returns a rendered Secret with the named keys under field.
func secret(name, field string, keys ...string) *unstructured.Unstructured {
	m := map[string]any{}
	for _, k := range keys {
		m[k] = "MQ=="
	}
	return &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "v1",
		"kind":       "Secret",
		"metadata":   map[string]any{"name": name, "namespace": "default"},
		field:        m,
	}}
}

func TestRemovedSecretKeys(t *testing.T) {
	written := served(t, "secret-string-data")
	mixed := served(t, "secret-two-runtimes")
	immutable := written.DeepCopy()
	require.NoError(t, unstructured.SetNestedField(immutable.Object, true, "immutable"))
	unrecorded := written.DeepCopy()
	unrecorded.SetManagedFields(nil)
	unreadable := written.DeepCopy()
	fields := unreadable.Object["metadata"].(map[string]any)["managedFields"].([]any)
	fields[0].(map[string]any)["fieldsType"] = "FieldsV2"
	configMap := written.DeepCopy()
	configMap.SetKind("ConfigMap")
	renderedConfigMap := secret("s", "data")
	renderedConfigMap.SetKind("ConfigMap")

	for _, tt := range []struct {
		name string
		in   fieldowner.Input
		want []string
	}{
		{"a key written through stringData and no longer rendered", fieldowner.Input{Live: written, Rendered: secret("s", "data", "new"), Managers: runtimes}, []string{"leaked"}},
		{"a render that keeps stringData is judged the same way", fieldowner.Input{Live: written, Rendered: secret("s", "stringData", "new"), Managers: runtimes}, []string{"leaked"}},
		{"every key gone", fieldowner.Input{Live: written, Rendered: secret("s", "data"), Managers: runtimes}, []string{"leaked", "new"}},
		{"nothing gone", fieldowner.Input{Live: written, Rendered: secret("s", "data", "new", "leaked"), Managers: runtimes}, nil},
		{"keys another manager holds are left", fieldowner.Input{Live: mixed, Rendered: secret("t", "data", "a"), Managers: runtimes}, []string{"gone"}},
		{"a key of a runtime that is not passed is left", fieldowner.Input{Live: mixed, Rendered: secret("t", "data", "a"), Managers: []string{"opm-cli"}}, nil},
		{"the data form records no stringData", fieldowner.Input{Live: served(t, "secret-data"), Rendered: secret("s", "data"), Managers: runtimes}, nil},
		{"an immutable Secret", fieldowner.Input{Live: immutable, Rendered: secret("s", "data"), Managers: runtimes}, nil},
		{"absent managed fields", fieldowner.Input{Live: unrecorded, Rendered: secret("s", "data"), Managers: runtimes}, nil},
		{"unreadable managed fields", fieldowner.Input{Live: unreadable, Rendered: secret("s", "data"), Managers: runtimes}, nil},
		{"another kind", fieldowner.Input{Live: configMap, Rendered: renderedConfigMap, Managers: runtimes}, nil},
		{"a Secret that does not exist", fieldowner.Input{Rendered: secret("s", "data"), Managers: runtimes}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var before *unstructured.Unstructured
			if tt.in.Live != nil {
				before = tt.in.Live.DeepCopy()
			}
			assert.Equal(t, tt.want, fieldowner.RemovedSecretKeys(tt.in))
			assert.Equal(t, before, tt.in.Live, "the live object is not modified")
		})
	}
}
