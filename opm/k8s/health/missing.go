package health

import "k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

// ExpiresAfterFinish reports whether obj is a Job of the batch group that sets
// spec.ttlSecondsAfterFinished, so the cluster deletes it some time after it
// finishes. A frontend that judges a recorded Job without a render, such as a
// status command, records this answer for the Job when it applies it.
func ExpiresAfterFinish(obj *unstructured.Unstructured) bool {
	gvk := obj.GroupVersionKind()
	if gvk.Group != "batch" || gvk.Kind != kindJob {
		return false
	}
	ttl, _, _ := unstructured.NestedFieldNoCopy(obj.Object, "spec", "ttlSecondsAfterFinished") //nolint:errcheck // a spec that is no object sets no TTL
	return ttl != nil
}

// MissingObject is what is known about a recorded object that no longer
// exists in the cluster.
type MissingObject struct {
	// ExpiresAfterFinish is the answer of [ExpiresAfterFinish] for the object,
	// read from the current render or recorded when it was applied. False when
	// neither is at hand.
	ExpiresAfterFinish bool
	// Applied reports that the frontend's record shows the object as applied:
	// the last apply finished, and, where the caller is about to apply, what
	// it would apply has the same render digest as that one.
	Applied bool
}

// EvaluateMissing judges a recorded object that does not exist. It is
// [Complete] for a Job that the cluster deletes after it finishes and that the
// record shows as applied: it counts as finished and cleaned up, so it is
// healthy and a frontend does not create it again while the render digest is
// unchanged. Every other case is [Missing].
//
// Complete here does not say that the Job succeeded: a failed Job expires the
// same way, and one deleted by hand before it finished cannot be told apart,
// since nothing records a Job's outcome.
func EvaluateMissing(m MissingObject) Status {
	if m.ExpiresAfterFinish && m.Applied {
		return Complete
	}
	return Missing
}
