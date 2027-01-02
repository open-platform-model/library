package health

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEvaluate_CustomRecorded(t *testing.T) {
	assert.Equal(t, Ready, Evaluate(recorded(t, "custom-ready")))

	changed := Evaluate(recorded(t, "custom-ready-then-changed"))
	assert.Equal(t, NotReady, changed, "Ready is about the version before the change")
	assert.False(t, IsHealthy(changed))
}

// Every object here has the generation 3.
func TestEvaluate_CustomGeneration(t *testing.T) {
	// seen is a condition that names the generation it is about.
	seen := func(conditionType, status string, generation int64) map[string]any {
		c := cond(conditionType, status)
		c["observedGeneration"] = generation
		return c
	}
	// status is a status that names the generation it is about.
	status := func(generation int64, list ...any) map[string]any {
		s := map[string]any{"observedGeneration": generation}
		if len(list) > 0 {
			s["conditions"] = list
		}
		return s
	}
	// parents is the status of a route, with one list of conditions for each gateway.
	parents := func(list ...map[string]any) map[string]any {
		var all []any
		for _, p := range list {
			all = append(all, p)
		}
		return map[string]any{"parents": all}
	}
	tests := []struct {
		name     string
		status   map[string]any
		expected Status
	}{
		{"the status is about an earlier generation", status(2, cond("Ready", "True")), NotReady},
		{"the Ready condition is about an earlier generation", conditions(seen("Ready", "True", 2)), NotReady},
		{"both are about an earlier generation", status(2, seen("Ready", "True", 2)), NotReady},
		{"only the condition is behind", status(3, seen("Ready", "True", 2)), NotReady},
		{"only the status is behind", status(2, seen("Ready", "True", 3)), NotReady},
		{"the status is never filled and the condition is behind", status(0, seen("Ready", "True", 2)), NotReady},
		{"the condition is never filled and the status is behind", status(2, seen("Ready", "True", 0)), NotReady},
		{"an old status without a Ready condition", status(2), NotReady},
		{"an old status with another condition only", status(2, cond("Synced", "True")), NotReady},

		{"both are about this generation", status(3, seen("Ready", "True", 3)), Ready},
		{"the status is never filled", status(0, cond("Ready", "True")), Ready},
		{"the condition is never filled", conditions(seen("Ready", "True", 0)), Ready},
		{"nothing names a generation", conditions(cond("Ready", "True")), Ready},
		{"another condition is behind", status(3, seen("Synced", "True", 2), seen("Ready", "True", 3)), Ready},
		{"not ready in this generation", status(3, seen("Ready", "False", 3)), NotReady},
		{"this generation without a Ready condition", status(3), Applied},
		{"never filled, without a Ready condition", status(0), Applied},
		{"no generation is named, without a Ready condition", conditions(cond("Synced", "True")), Applied},
		{"every report is behind, without a Ready condition", conditions(seen("Synced", "True", 2), seen("Accepted", "False", 1), cond("Bound", "True")), NotReady},
		{"one report is about this generation", conditions(seen("Synced", "True", 2), seen("Accepted", "False", 3)), Applied},
		{"the status is about this generation and a condition is behind", status(3, seen("Synced", "True", 2)), Applied},
		{"a condition is never filled and another is behind", conditions(seen("Synced", "True", 0), seen("Accepted", "True", 2)), NotReady},
		{"every parent is behind", parents(conditions(seen("Accepted", "True", 2)), conditions(seen("Accepted", "True", 1))), NotReady},
		{"one parent has read it", parents(conditions(seen("Accepted", "True", 2)), conditions(seen("Accepted", "True", 3))), Applied},
		{"one parent names no generation and the other is behind", parents(conditions(cond("Accepted", "True")), conditions(seen("Accepted", "True", 2))), NotReady},
		{"a parent has an old and a current condition", parents(conditions(seen("Accepted", "True", 2), seen("ResolvedRefs", "True", 3))), Applied},
		{"a Ready condition without a generation counts, whatever another says", conditions(seen("Synced", "True", 2), cond("Ready", "True")), Ready},
		{"the parents name no generation", parents(conditions(cond("Accepted", "True"))), Applied},
		{"what stands there is no condition", map[string]any{"conditions": "x", "parents": []any{"x", map[string]any{"conditions": []any{"x"}}}}, Applied},
		{"no status", nil, Applied},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, Evaluate(object("example.com/v1", "Widget", 3, tc.status)))
		})
	}
}

// An object whose API server counts no generations is never behind.
func TestEvaluate_CustomWithoutGeneration(t *testing.T) {
	obj := object("example.com/v1", "Widget", 0, map[string]any{"observedGeneration": int64(1), "conditions": []any{cond("Ready", "True")}})
	assert.Equal(t, Ready, Evaluate(obj))
}

// The rule is for kinds without a rule of their own.
func TestEvaluate_GenerationLeavesOtherKindsAlone(t *testing.T) {
	old := map[string]any{"observedGeneration": int64(2)}
	assert.Equal(t, Applied, Evaluate(object("policy/v1", "PodDisruptionBudget", 3, old)))
	assert.Equal(t, Applied, Evaluate(object("batch/v1", "CronJob", 3, old)))
}

// Traefik 3.8.3 wrote the statuses on an API server 1.38, except for the one of
// gateway-new, which its definition filled in.
func TestEvaluate_GatewayRecorded(t *testing.T) {
	for name, expected := range map[string]Status{
		"gateway-new":          Applied, // the definition fills in conditions that name no generation
		"gateway-changed":      NotReady,
		"gateway-read-again":   Applied,
		"httproute-changed":    NotReady,
		"httproute-read-again": Applied,
	} {
		assert.Equal(t, expected, Evaluate(recorded(t, name)), name)
	}
}

// A storage migration leaves a condition about an earlier generation on a
// definition, and nothing brings it up to date.
func TestEvaluate_DefinitionAfterAMigration(t *testing.T) {
	migrated := cond("StorageMigrating", "False")
	migrated["observedGeneration"] = int64(2)
	status := conditions(cond("NamesAccepted", "True"), cond("Established", "True"), migrated)
	assert.Equal(t, Applied, Evaluate(object("apiextensions.k8s.io/v1", "CustomResourceDefinition", 3, status)))
	assert.Equal(t, NotReady, Evaluate(object("example.com/v1", "CustomResourceDefinition", 3, status)), "a foreign kind of that name")
}
