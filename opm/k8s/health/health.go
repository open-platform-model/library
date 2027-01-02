package health

import (
	"strings"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// Status is the readiness of one Kubernetes object, or the aggregate of
// several. Its values are the constants below, and, for a
// PersistentVolumeClaim, the raw value of status.phase (such as "Pending" or
// "Lost").
type Status string

const (
	// Ready means the resource is ready and healthy.
	Ready Status = "Ready"
	// NotReady means the resource exists but is not yet ready.
	NotReady Status = "NotReady"
	// Complete means the resource has completed (e.g., a Job).
	Complete Status = "Complete"
	// Unknown means the health state could not be determined.
	Unknown Status = "Unknown"
	// Missing means the resource is tracked in the inventory but no longer
	// exists on the cluster (deleted outside of OPM).
	Missing Status = "Missing"
	// Applied means the resource exists on the cluster and has no
	// readiness concept (RBAC, identity, config, networking objects, custom
	// resources that report no Ready condition). An object whose status is
	// about an earlier generation is NotReady instead. It says the object was
	// applied, nothing more, and counts as healthy.
	Applied Status = "Applied"
	// Bound means a PersistentVolumeClaim is bound to a PersistentVolume.
	Bound Status = "Bound"
)

// Kubernetes kind names the evaluator branches on.
const (
	kindDeployment            = "Deployment"
	kindStatefulSet           = "StatefulSet"
	kindDaemonSet             = "DaemonSet"
	kindJob                   = "Job"
	kindPersistentVolumeClaim = "PersistentVolumeClaim"
)

// conditionStatusTrue is the Kubernetes condition status value representing "true".
const conditionStatusTrue = "True"

// conditionTypeReady is the Kubernetes condition type for readiness.
// Distinct from Status "Ready" — this is the .conditions[].type field value.
const conditionTypeReady = "Ready"

// workloadKinds are resources evaluated by rollout state (generation, replica
// counts and, for Deployments, the Progressing condition) rather than by an
// Available/Ready condition alone.
var workloadKinds = map[string]bool{
	kindDeployment: true,
}

// passiveKinds are resources with no readiness concept: they are reported as
// Applied as soon as they exist.
// Note: PersistentVolumeClaim is intentionally excluded — it has a lifecycle
// phase (Pending → Bound → Lost) evaluated by evaluatePVCHealth.
// Note: DaemonSet is intentionally excluded — it is a workload, evaluated by
// evaluateDaemonSetHealth.
var passiveKinds = map[string]bool{
	"ConfigMap":           true,
	"Secret":              true,
	"Service":             true,
	"ServiceAccount":      true,
	"Namespace":           true,
	"ClusterRole":         true,
	"ClusterRoleBinding":  true,
	"Role":                true,
	"RoleBinding":         true,
	"Ingress":             true,
	"NetworkPolicy":       true,
	"PodDisruptionBudget": true,
	"ResourceQuota":       true,
	"LimitRange":          true,
	"StorageClass":        true,
	"PriorityClass":       true,
}

// Evaluate determines the health status of a Kubernetes resource
// based on its kind, API group and status conditions. It judges the object it
// is given and reads nothing else.
func Evaluate(resource *unstructured.Unstructured) Status {
	// A kind of another group can share its name with one of Kubernetes.
	if !ofKubernetes(resource) && !foreignRollout(resource) {
		return evaluateCustomHealth(resource)
	}

	kind := resource.GetKind()

	// Deployment: rollout state, not just the Available condition
	if workloadKinds[kind] {
		return evaluateWorkloadHealth(resource)
	}

	// StatefulSet: does not emit status conditions; check rollout counters
	if kind == kindStatefulSet {
		return evaluateStatefulSetHealth(resource)
	}

	// DaemonSet: does not reliably emit conditions; check rollout counters
	if kind == kindDaemonSet {
		return evaluateDaemonSetHealth(resource)
	}

	// Jobs: check Complete condition
	if kind == kindJob {
		return evaluateJobHealth(resource)
	}

	// CronJobs: scheduled, no readiness phase
	if kind == "CronJob" {
		return Applied
	}

	// PersistentVolumeClaim: has a lifecycle phase (Pending → Bound → Lost).
	if kind == kindPersistentVolumeClaim {
		return evaluatePVCHealth(resource)
	}

	// Passive resources: applied on creation, no readiness phase
	if passiveKinds[kind] {
		return Applied
	}

	// Every other kind: its generation and its Ready condition, else passive
	return evaluateCustomHealth(resource)
}

// ofKubernetes reports whether the API group of resource is one of Kubernetes:
// the core group, one without a dot such as apps, or one that ends in .k8s.io.
// A custom resource definition cannot have a group without a dot, and the API
// server protects that suffix.
func ofKubernetes(resource *unstructured.Unstructured) bool {
	group := resource.GroupVersionKind().Group
	return !strings.Contains(group, ".") || strings.HasSuffix(group, ".k8s.io")
}

// rolloutFields are the status fields that only a rollout has. An API server
// leaves out a count of zero, so one of them is enough.
var rolloutFields = map[string][]string{
	kindDeployment:  {"updatedReplicas", "unavailableReplicas"},
	kindStatefulSet: {"updatedReplicas", "updateRevision"},
	kindDaemonSet:   {"desiredNumberScheduled"},
}

// foreignRollout reports whether resource, of a group that is not of
// Kubernetes, is a workload to judge by its rollout: it has no Ready condition,
// and its status has a field of a rollout. An object without a status is one
// too, because the program that looks after it has not seen it yet.
func foreignRollout(resource *unstructured.Unstructured) bool {
	fields, workload := rolloutFields[resource.GetKind()]
	if !workload {
		return false
	}
	for _, c := range getConditions(resource) {
		if c.Type == conditionTypeReady {
			return false
		}
	}
	status, _, _ := unstructured.NestedMap(resource.Object, "status") //nolint:errcheck // what is no object is no status
	if len(status) == 0 {
		return true
	}
	for _, field := range fields {
		if _, has := status[field]; has {
			return true
		}
	}
	return false
}

// IsHealthy returns true if the given health status represents a healthy state.
// Healthy statuses are: Ready, Applied, Complete, Bound.
// Every caller that decides "is this resource fine" goes through here.
func IsHealthy(status Status) bool {
	return status == Ready || status == Applied ||
		status == Complete || status == Bound
}

// Aggregate counts the healthy statuses among statuses and returns the
// aggregate with the ready count and the total. unhealthy is the number of
// tracked objects that have no status to give: missing from the cluster, or
// not readable. Each counts toward total and never toward ready. The
// aggregate is Unknown when the total is zero, Ready when every counted object
// is healthy, and NotReady otherwise.
func Aggregate(statuses []Status, unhealthy int) (status Status, ready, total int) {
	total = len(statuses) + unhealthy
	if total == 0 {
		return Unknown, 0, 0
	}
	for _, s := range statuses {
		if IsHealthy(s) {
			ready++
		}
	}
	if ready == total {
		return Ready, ready, total
	}
	return NotReady, ready, total
}

// ProgressDeadlineExceeded reports whether obj is a Deployment whose
// controller has observed its current generation and reports the rollout
// stalled: a Progressing condition with the reason ProgressDeadlineExceeded.
// [Evaluate] reports such a Deployment as NotReady, the same status as one
// still rolling out; this predicate tells the two apart. A condition left
// from an earlier rollout does not count until the controller has observed
// the current generation. Every other kind reports false, a Deployment of a
// group that is not of Kubernetes included.
func ProgressDeadlineExceeded(obj *unstructured.Unstructured) bool {
	if obj.GetKind() != kindDeployment || !ofKubernetes(obj) || !generationObserved(obj) {
		return false
	}
	for _, c := range getConditions(obj) {
		if c.Type == "Progressing" && c.Reason == conditionReasonProgressDeadline {
			return true
		}
	}
	return false
}

// evaluatePVCHealth reads the PVC lifecycle phase from status.phase.
// Bound → Bound (green), Pending/Lost → their raw phase (yellow).
// Falls back to Ready for PVCs with no status yet (e.g. just created).
func evaluatePVCHealth(resource *unstructured.Unstructured) Status {
	phase, _, _ := unstructured.NestedString(resource.Object, "status", "phase") //nolint:errcheck // best-effort PVC phase display
	if phase != "" {
		return Status(phase)
	}
	return Ready // fallback: PVC created but not yet provisioned
}

// conditionReasonProgressDeadline is the Progressing condition reason a
// Deployment carries once its rollout has stalled past progressDeadlineSeconds.
const conditionReasonProgressDeadline = "ProgressDeadlineExceeded"

// evaluateWorkloadHealth reports whether a Deployment has finished rolling out.
// The Available condition alone is not enough: it stays True while the old
// ReplicaSet serves traffic during a stuck upgrade. A Deployment is healthy
// only when the controller has observed the current generation, every replica
// is on the new template and available, and no old replicas linger.
func evaluateWorkloadHealth(resource *unstructured.Unstructured) Status {
	if !generationObserved(resource) {
		return NotReady
	}
	for _, c := range getConditions(resource) {
		if c.Type == "Progressing" && c.Reason == conditionReasonProgressDeadline {
			return NotReady
		}
	}

	desired := specReplicas(resource)
	updated := statusInt(resource, "updatedReplicas")
	available := statusInt(resource, "availableReplicas")
	total := statusInt(resource, "replicas")

	if updated != desired || available != desired || total > updated {
		return NotReady
	}
	return Ready
}

// evaluateStatefulSetHealth reports whether a StatefulSet has finished
// rolling out. StatefulSets do not emit Available/Ready status conditions;
// readiness is signaled by the controller observing the current generation,
// the update revision becoming the current revision, and the replica counters
// reaching spec.replicas. With a RollingUpdate partition (or the OnDelete
// strategy) the revisions legitimately differ, so only the counters the
// strategy guarantees are required.
func evaluateStatefulSetHealth(resource *unstructured.Unstructured) Status {
	if !generationObserved(resource) {
		return NotReady
	}

	desired := specReplicas(resource)
	if statusInt(resource, "readyReplicas") != desired {
		return NotReady
	}

	strategy, _, _ := unstructured.NestedString(resource.Object, "spec", "updateStrategy", "type") //nolint:errcheck // best-effort strategy read
	switch strategy {
	case "OnDelete":
		return Ready
	default: // RollingUpdate is the default strategy
		partition, _, _ := unstructured.NestedInt64(resource.Object, "spec", "updateStrategy", "rollingUpdate", "partition") //nolint:errcheck // best-effort partition read
		if partition > 0 {
			if statusInt(resource, "updatedReplicas") < desired-partition {
				return NotReady
			}
			return Ready
		}
	}

	if statusInt(resource, "updatedReplicas") != desired {
		return NotReady
	}
	updateRev, _, _ := unstructured.NestedString(resource.Object, "status", "updateRevision")   //nolint:errcheck // best-effort revision read
	currentRev, _, _ := unstructured.NestedString(resource.Object, "status", "currentRevision") //nolint:errcheck // best-effort revision read
	if updateRev != currentRev {
		return NotReady
	}
	return Ready
}

// evaluateDaemonSetHealth reports whether a DaemonSet has finished rolling
// out: the current generation is observed and every node that should run a
// pod runs an updated, available one.
func evaluateDaemonSetHealth(resource *unstructured.Unstructured) Status {
	if !generationObserved(resource) {
		return NotReady
	}
	desired := statusInt(resource, "desiredNumberScheduled")
	if statusInt(resource, "updatedNumberScheduled") != desired || statusInt(resource, "numberAvailable") != desired {
		return NotReady
	}
	return Ready
}

// generationObserved reports whether status.observedGeneration has caught up
// with metadata.generation, i.e. the controller has seen the latest spec.
func generationObserved(resource *unstructured.Unstructured) bool {
	observed, _, _ := unstructured.NestedInt64(resource.Object, "status", "observedGeneration") //nolint:errcheck // best-effort generation read
	return observed >= resource.GetGeneration()
}

// specReplicas returns spec.replicas, which defaults to 1 when omitted.
func specReplicas(resource *unstructured.Unstructured) int64 {
	desired, found, _ := unstructured.NestedInt64(resource.Object, "spec", "replicas") //nolint:errcheck // best-effort replica count
	if !found {
		return 1
	}
	return desired
}

// statusInt returns an integer status field, 0 when absent.
func statusInt(resource *unstructured.Unstructured, field string) int64 {
	v, _, _ := unstructured.NestedInt64(resource.Object, "status", field) //nolint:errcheck // best-effort status counter
	return v
}

// evaluateJobHealth checks the Complete condition on Job resources.
func evaluateJobHealth(resource *unstructured.Unstructured) Status {
	conditions := getConditions(resource)
	for _, c := range conditions {
		if c.Type == "Complete" {
			if c.Status == conditionStatusTrue {
				return Complete
			}
		}
		if c.Type == "Failed" {
			if c.Status == conditionStatusTrue {
				return NotReady
			}
		}
	}
	return NotReady
}

// evaluateCustomHealth checks for a Ready condition on every kind without a rule
// of its own: custom resources, and kinds such as a ReplicaSet or a Pod.
// A status that says it is about an earlier generation is NotReady. If no Ready
// condition exists, the resource is NotReady while all its reports are about an
// earlier generation, and passive (Applied) otherwise.
func evaluateCustomHealth(resource *unstructured.Unstructured) Status {
	status, _, _ := unstructured.NestedMap(resource.Object, "status") //nolint:errcheck // an absent status says nothing
	if observedEarlier(status, resource) {
		return NotReady
	}
	conditions := getConditions(resource)
	for _, c := range conditions {
		if c.Type == conditionTypeReady {
			if c.ObservedEarlier {
				return NotReady
			}
			if c.Status == conditionStatusTrue {
				return Ready
			}
			return NotReady
		}
	}
	if !isDefinition(resource) && everyReportEarlier(status, resource) {
		return NotReady
	}
	// No Ready condition: treat as passive
	return Applied
}

// isDefinition reports whether resource is a custom resource definition. The
// conditions that say whether it is served name no generation. The one that a
// storage migration leaves behind does, and nothing brings it up to date.
func isDefinition(resource *unstructured.Unstructured) bool {
	gvk := resource.GroupVersionKind()
	return gvk.Group == "apiextensions.k8s.io" && gvk.Kind == "CustomResourceDefinition"
}

// everyReportEarlier reports whether a generation is named in the status, its
// conditions or the conditions of its parents, and each one named is an earlier
// one than the resource has. A route has a parent for each of its gateways. One
// report about the current generation is enough, because some controllers leave
// an old one behind for good.
func everyReportEarlier(status map[string]interface{}, resource *unstructured.Unstructured) bool {
	reports := append([]interface{}{status}, listIn(status, "conditions")...)
	for _, parent := range listIn(status, "parents") {
		reports = append(reports, listIn(parent, "conditions")...)
	}
	earlier := false
	for _, raw := range reports {
		report, _ := raw.(map[string]interface{})                                                    //nolint:errcheck // what is no object names no generation
		if observed, _, _ := unstructured.NestedInt64(report, "observedGeneration"); observed <= 0 { //nolint:errcheck // what is no number says nothing
			continue
		}
		if !observedEarlier(report, resource) {
			return false
		}
		earlier = true
	}
	return earlier
}

// listIn returns the list that from has under name, nil when it has none.
func listIn(from interface{}, name string) []interface{} {
	object, _ := from.(map[string]interface{}) //nolint:errcheck // what is no object has no list
	list, _ := object[name].([]interface{})    //nolint:errcheck // what is no list has no entry
	return list
}

// observedEarlier reports whether the observedGeneration of a status or of a
// condition is an earlier one than the resource has. Zero says nothing: a
// generation begins at one, and some controllers never fill the field.
func observedEarlier(from map[string]interface{}, resource *unstructured.Unstructured) bool {
	observed, _, _ := unstructured.NestedInt64(from, "observedGeneration") //nolint:errcheck // what is no number says nothing
	return observed > 0 && observed < resource.GetGeneration()
}

// condition represents a Kubernetes status condition.
type condition struct {
	Type   string
	Status string
	Reason string
	// ObservedEarlier is true when the condition is about an earlier generation.
	ObservedEarlier bool
}

// getConditions extracts status conditions from an unstructured resource.
func getConditions(resource *unstructured.Unstructured) []condition {
	status, found, err := unstructured.NestedMap(resource.Object, "status")
	if err != nil || !found {
		return nil
	}

	rawConditions, found, err := unstructured.NestedSlice(status, "conditions")
	if err != nil || !found {
		return nil
	}

	var conditions []condition
	for _, raw := range rawConditions {
		c, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}

		condType, _, _ := unstructured.NestedString(c, "type")     //nolint:errcheck // best-effort condition parsing
		condStatus, _, _ := unstructured.NestedString(c, "status") //nolint:errcheck // best-effort condition parsing

		condReason, _, _ := unstructured.NestedString(c, "reason") //nolint:errcheck // best-effort condition parsing

		if condType != "" {
			conditions = append(conditions, condition{
				Type:   condType,
				Status: condStatus,
				Reason: condReason,

				ObservedEarlier: observedEarlier(c, resource),
			})
		}
	}

	return conditions
}
