package fieldowner

import "k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

// ReplicasHandoverManager is the field manager that keeps spec.replicas of a
// workload while its runtime stops applying the field. No runtime applies
// anything else with it.
const ReplicasHandoverManager = "opm-replicas-handover"

// ReplicasHandover is the apply a frontend sends before its own, so that
// spec.replicas keeps its value.
type ReplicasHandover struct {
	// Manager is the field manager to apply with: [ReplicasHandoverManager].
	Manager string
	// Apply is the whole server-side apply document: the object's apiVersion,
	// kind, name and namespace, and spec.replicas at the live value.
	Apply *unstructured.Unstructured
}

// HandOverReplicas reports whether the apply of in.Rendered would reset
// spec.replicas of the live object, and returns the apply that prevents it.
// It does so only for a Deployment or a StatefulSet of the apps group whose
// rendered object has no spec.replicas, where one of in.Managers applied the
// field and no other manager holds it. A field that another manager also
// holds, such as an autoscaler through the scale subresource or
// [ReplicasHandoverManager] itself, keeps its value without help.
//
// The frontend sends the document as a server-side apply under the returned
// manager, without force, before its own apply, and does not send its own
// apply when that fails: a conflict means another writer changed the count
// since the read, so read the object again and judge again. Once the document
// is applied the verdict is false, so a retry is safe.
func HandOverReplicas(in Input) (ReplicasHandover, bool) {
	if !in.judgeable() || !scaledWorkload(in.Live) {
		return ReplicasHandover{}, false
	}
	if v, _, _ := unstructured.NestedFieldNoCopy(in.Rendered.Object, "spec", "replicas"); v != nil { //nolint:errcheck // a spec that is no object renders no replicas
		return ReplicasHandover{}, false
	}
	replicas, ok := liveReplicas(in.Live)
	if !ok || !onlyOursHoldReplicas(in) {
		return ReplicasHandover{}, false
	}
	metadata := map[string]any{"name": in.Live.GetName()}
	if ns := in.Live.GetNamespace(); ns != "" {
		metadata["namespace"] = ns
	}
	return ReplicasHandover{
		Manager: ReplicasHandoverManager,
		Apply: &unstructured.Unstructured{Object: map[string]any{
			"apiVersion": in.Rendered.GetAPIVersion(),
			"kind":       in.Live.GetKind(),
			"metadata":   metadata,
			"spec":       map[string]any{"replicas": replicas},
		}},
	}, true
}

func scaledWorkload(obj *unstructured.Unstructured) bool {
	gvk := obj.GroupVersionKind()
	return gvk.Group == "apps" && (gvk.Kind == "Deployment" || gvk.Kind == "StatefulSet")
}

// liveReplicas reads spec.replicas as a whole number, from an object decoded
// with int64 or with float64 numbers.
func liveReplicas(obj *unstructured.Unstructured) (int64, bool) {
	v, _, _ := unstructured.NestedFieldNoCopy(obj.Object, "spec", "replicas") //nolint:errcheck // a spec that is no object has no replicas
	switch n := v.(type) {
	case int64:
		return n, true
	case float64:
		return int64(n), n == float64(int64(n))
	}
	return 0, false
}

// onlyOursHoldReplicas reports whether one of the caller's managers applied
// spec.replicas and nothing else holds it.
func onlyOursHoldReplicas(in Input) bool {
	all, ok := entries(in.Live)
	if !ok {
		return false
	}
	applied := false
	for _, e := range all {
		if !e.has("spec", "replicas") {
			continue
		}
		if !in.ours(e.manager) {
			return false
		}
		applied = applied || (e.applied && e.subresource == "")
	}
	return applied
}
