package health

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// A kind of another API group that shares its name with one of Kubernetes is
// judged by its Ready condition.
func TestEvaluate_ForeignGroup(t *testing.T) {
	kinds := []string{
		"serving.knative.dev/v1 Service", "projectcalico.org/v3 NetworkPolicy", "batch.volcano.sh/v1alpha1 Job",
		"example.com/v1 Deployment", "example.com/v1 StatefulSet", "example.com/v1 DaemonSet", "example.com/v1 CronJob",
		"example.com/v1 PersistentVolumeClaim", "jobset.x-k8s.io/v1 Secret", "notk8s.io/v1 Ingress", "k8s.io.example.com/v1 Role", "a.k8s.io.example.com/v1 Service",
	}
	for _, name := range kinds {
		version, kind := split(name)
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, NotReady, Evaluate(object(version, kind, 1, conditions(cond("Ready", "False")))))
			assert.Equal(t, Ready, Evaluate(object(version, kind, 1, conditions(cond("Ready", "True")))))
			assert.Equal(t, Applied, Evaluate(object(version, kind, 1, nil)))
			assert.Equal(t, NotReady, Evaluate(object(version, kind, 2, map[string]any{"observedGeneration": int64(1)})))
		})
	}
}

// The kinds of Kubernetes keep their rules in each group and version that has
// had them.
func TestEvaluate_GroupsOfKubernetes(t *testing.T) {
	notReady := conditions(cond("Ready", "False"))
	for _, name := range []string{
		"v1 Service", "v1 Secret", "extensions/v1beta1 Ingress", "networking.k8s.io/v1 Ingress", "extensions/v1beta1 NetworkPolicy",
		"networking.k8s.io/v1 NetworkPolicy", "rbac.authorization.k8s.io/v1 ClusterRole", "rbac.authorization.k8s.io/v1beta1 RoleBinding",
		"policy/v1beta1 PodDisruptionBudget", "storage.k8s.io/v1 StorageClass", "scheduling.k8s.io/v1 PriorityClass", "batch/v1beta1 CronJob",
	} {
		version, kind := split(name)
		assert.Equal(t, Applied, Evaluate(object(version, kind, 1, notReady)), name)
	}
	for _, version := range []string{"apps/v1", "apps/v1beta2", "extensions/v1beta1"} {
		done := map[string]any{"observedGeneration": int64(1), "replicas": int64(1), "updatedReplicas": int64(1), "availableReplicas": int64(1)}
		assert.Equal(t, Ready, Evaluate(object(version, "Deployment", 1, done)), version)
		assert.Equal(t, Ready, Evaluate(object(version, "DaemonSet", 1, done)), version)
	}
	assert.Equal(t, Complete, Evaluate(object("batch/v1", "Job", 1, conditions(cond("Complete", "True")))))
	assert.Equal(t, Bound, Evaluate(object("v1", "PersistentVolumeClaim", 1, map[string]any{"phase": "Bound"})))
	// Kinds of events.k8s.io have no rule of their own and no Ready condition.
	assert.Equal(t, Applied, Evaluate(object("events.k8s.io/v1", "Event", 1, nil)))
}

// A deadline of another program is no failure that Kubernetes reports.
func TestFailed_ForeignGroup(t *testing.T) {
	late := map[string]any{"observedGeneration": int64(1), "conditions": []any{map[string]any{"type": "Progressing", "status": "False", "reason": "ProgressDeadlineExceeded"}}}
	for version, expected := range map[string]bool{"example.com/v1": false, "apps/v1": true, "extensions/v1beta1": true} {
		obj := object(version, "Deployment", 1, late)
		assert.Equal(t, expected, ProgressDeadlineExceeded(obj), version)
		_, failed := Failed(obj)
		assert.Equal(t, expected, failed, version)
	}
}

// split parts "apps/v1 Deployment" into the version and the kind.
func split(name string) (version, kind string) {
	version, kind, _ = strings.Cut(name, " ")
	return version, kind
}
