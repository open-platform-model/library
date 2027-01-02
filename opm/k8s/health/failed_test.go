package health

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// recorded reads an object as an API server of Kubernetes 1.37 stored it. No
// controller ran there: the status was written by hand, in the form that the
// controllers of Kubernetes give it, and the API server accepted it.
func recorded(t *testing.T, name string) *unstructured.Unstructured {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name+".json"))
	require.NoError(t, err)
	obj := &unstructured.Unstructured{}
	require.NoError(t, obj.UnmarshalJSON(raw))
	return obj
}

// object builds an object of any kind, with or without a status.
func object(apiVersion, kind string, generation int64, status map[string]any) *unstructured.Unstructured {
	obj := makeWorkload(kind, generation, nil, status)
	obj.SetAPIVersion(apiVersion)
	return obj
}

func conditions(list ...any) map[string]any {
	return map[string]any{"conditions": list}
}

func cond(conditionType, status string) map[string]any {
	return map[string]any{"type": conditionType, "status": status}
}

func TestFailed_Reasons(t *testing.T) {
	assert.Equal(t, "JobFailed", ReasonJobFailed)
	assert.Equal(t, "ProgressDeadlineExceeded", ReasonProgressDeadlineExceeded)
}

func TestFailed_Recorded(t *testing.T) {
	tests := []struct {
		name, recorded, reason string
		failed                 bool
	}{
		{name: "a Job ended in failure", recorded: "job-failed", reason: "JobFailed", failed: true},
		{name: "a pod of a Job failed and the next one runs", recorded: "job-with-failed-pod"},
		{name: "a Job is about to fail and its pods still end", recorded: "job-about-to-fail"},
		{name: "a Deployment is stuck", recorded: "deployment-stuck", reason: "ProgressDeadlineExceeded", failed: true},
		{name: "a stuck Deployment was changed", recorded: "deployment-stuck-then-changed"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			obj := recorded(t, tc.recorded)
			reason, failed := Failed(obj)
			assert.Equal(t, tc.failed, failed)
			assert.Equal(t, tc.reason, reason)
			assert.Equal(t, NotReady, Evaluate(obj), "the status tells no failure apart")
		})
	}
}

func TestFailed_Job(t *testing.T) {
	tests := []struct {
		name   string
		status map[string]any
		failed bool
	}{
		{name: "Failed stands after another condition", status: conditions(cond("Suspended", "False"), cond("Failed", "True")), failed: true},
		{name: "Failed is False", status: conditions(cond("Failed", "False"))},
		{name: "Failed is Unknown", status: conditions(cond("Failed", "Unknown"))},
		{name: "complete, after a pod failed", status: map[string]any{"failed": int64(2), "succeeded": int64(1), "conditions": []any{cond("Complete", "True")}}},
		{name: "complete, and Failed is False", status: conditions(cond("Complete", "True"), cond("Failed", "False"))},
		{name: "suspended", status: conditions(cond("Suspended", "True"))},
		{name: "no status yet"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reason, failed := Failed(object("batch/v1", "Job", 1, tc.status))
			assert.Equal(t, tc.failed, failed)
			if tc.failed {
				assert.Equal(t, "JobFailed", reason)
			} else {
				assert.Empty(t, reason)
			}
		})
	}
}

// Nothing here is a failure that Kubernetes names, although most of these are
// not healthy and some look broken.
func TestFailed_NothingElse(t *testing.T) {
	tests := []struct {
		name string
		obj  *unstructured.Unstructured
	}{
		{"a Job of another API group", object("batch.example.com/v1", "Job", 1, conditions(cond("Failed", "True")))},
		{"another kind of the group batch", object("batch/v1", "CronJob", 1, conditions(cond("Failed", "True")))},
		{"a Deployment still rolling out", object("apps/v1", "Deployment", 1, map[string]any{"observedGeneration": int64(1), "conditions": []any{cond("Available", "False"), cond("Progressing", "True")}})},
		{"a Deployment that cannot create pods", object("apps/v1", "Deployment", 1, map[string]any{"observedGeneration": int64(1), "conditions": []any{cond("ReplicaFailure", "True")}})},
		{"a Deployment with a Failed condition", object("apps/v1", "Deployment", 1, map[string]any{"observedGeneration": int64(1), "conditions": []any{cond("Failed", "True")}})},
		{"a StatefulSet that is not ready", object("apps/v1", "StatefulSet", 1, map[string]any{"observedGeneration": int64(1), "readyReplicas": int64(0)})},
		{"a StatefulSet with a Failed condition", object("apps/v1", "StatefulSet", 1, conditions(cond("Failed", "True")))},
		{"a DaemonSet that is not ready", object("apps/v1", "DaemonSet", 1, map[string]any{"observedGeneration": int64(1), "desiredNumberScheduled": int64(3)})},
		{"a claim in the phase Lost", object("v1", "PersistentVolumeClaim", 1, map[string]any{"phase": "Lost"})},
		{"a pod in the phase Failed", object("v1", "Pod", 1, map[string]any{"phase": "Failed"})},
		{"a custom resource with a Failed condition", object("example.com/v1", "Widget", 1, conditions(cond("Failed", "True")))},
		{"a custom resource that is not ready", object("example.com/v1", "Widget", 1, conditions(cond("Ready", "False")))},
		{"a custom resource past a deadline", object("example.com/v1", "Widget", 1, conditions(map[string]any{"type": "Progressing", "status": "False", "reason": "ProgressDeadlineExceeded"}))},
		{"a ConfigMap", object("v1", "ConfigMap", 0, nil)},
		{"an empty object", &unstructured.Unstructured{Object: map[string]any{}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reason, failed := Failed(tc.obj)
			assert.False(t, failed)
			assert.Empty(t, reason)
		})
	}
}

// TestFailed_AgreesWithComplete holds that an object that counts as complete
// has not failed, in either order of the conditions.
func TestFailed_AgreesWithComplete(t *testing.T) {
	for _, order := range [][]string{{"Complete", "Failed"}, {"Failed", "Complete"}} {
		job := makeResource("Job", []map[string]interface{}{
			{"type": order[0], "status": "True"}, {"type": order[1], "status": "True"},
		})
		job.SetAPIVersion("batch/v1")
		_, failed := Failed(job)
		assert.Equal(t, Evaluate(job) != Complete, failed, order[0]+" first")
	}
}
