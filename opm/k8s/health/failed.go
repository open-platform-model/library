package health

import "k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

// Reasons of [Failed]. A frontend prints them, so a value never changes
// spelling.
const (
	// ReasonJobFailed means a Job ended in failure.
	ReasonJobFailed = "JobFailed"
	// ReasonProgressDeadlineExceeded means the rollout of a Deployment is
	// stuck: it made no progress within its deadline.
	ReasonProgressDeadlineExceeded = "ProgressDeadlineExceeded"
)

// Failed reports whether Kubernetes says that obj failed for good, and why: a
// Job of the batch group with a true Failed condition, or a Deployment that
// [ProgressDeadlineExceeded] reports. [Evaluate] answers [NotReady] for both.
// The report can be older than the last apply: one that changes nothing leaves
// the generation, and a stuck Deployment says so until its rollout moves on.
// Every other object that is not healthy is not yet ready, whatever it looks
// like, and has no reason here.
func Failed(obj *unstructured.Unstructured) (reason string, failed bool) {
	if ProgressDeadlineExceeded(obj) {
		return ReasonProgressDeadlineExceeded, true
	}
	gvk := obj.GroupVersionKind()
	if gvk.Group != "batch" || gvk.Kind != kindJob || Evaluate(obj) == Complete {
		return "", false
	}
	for _, c := range getConditions(obj) {
		if c.Type == "Failed" && c.Status == conditionStatusTrue {
			return ReasonJobFailed, true
		}
	}
	return "", false
}
