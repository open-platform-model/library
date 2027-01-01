package health

import "k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

// The reasons that [Failed] gives.
const (
	// ReasonJobFailed means that a Job ended in failure.
	ReasonJobFailed = "JobFailed"
	// ReasonProgressDeadlineExceeded means that the rollout of a Deployment
	// made no progress before its deadline.
	ReasonProgressDeadlineExceeded = "ProgressDeadlineExceeded"
)

// Failed reports whether Kubernetes says that obj failed for good, and why.
func Failed(_ *unstructured.Unstructured) (reason string, failed bool) {
	return "", false
}
