package health_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/open-platform-model/library/opm/k8s/health"
)

func TestExpiresAfterFinish(t *testing.T) {
	object := func(apiVersion, kind string, spec map[string]any) *unstructured.Unstructured {
		return &unstructured.Unstructured{Object: map[string]any{"apiVersion": apiVersion, "kind": kind, "spec": spec}}
	}
	ttl := map[string]any{"ttlSecondsAfterFinished": int64(100)}

	assert.True(t, health.ExpiresAfterFinish(object("batch/v1", "Job", ttl)))
	assert.True(t, health.ExpiresAfterFinish(object("batch/v1", "Job", map[string]any{"ttlSecondsAfterFinished": int64(0)})))
	assert.False(t, health.ExpiresAfterFinish(object("batch/v1", "Job", map[string]any{})))
	assert.False(t, health.ExpiresAfterFinish(object("batch/v1", "Job", map[string]any{"ttlSecondsAfterFinished": nil})))
	assert.False(t, health.ExpiresAfterFinish(object("example.com/v1", "Job", ttl)))
	assert.False(t, health.ExpiresAfterFinish(object("batch/v1", "CronJob", ttl)))
}

func TestEvaluateMissing(t *testing.T) {
	got := health.EvaluateMissing(health.MissingObject{ExpiresAfterFinish: true, Applied: true})
	assert.Equal(t, health.Complete, got)
	assert.True(t, health.IsHealthy(got))

	for _, m := range []health.MissingObject{{}, {ExpiresAfterFinish: true}, {Applied: true}} {
		assert.Equal(t, health.Missing, health.EvaluateMissing(m), "%+v", m)
	}
}
