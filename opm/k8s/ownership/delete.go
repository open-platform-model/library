package ownership

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"

	"github.com/open-platform-model/library/opm/k8s/labels"
)

// SkipReason says why a delete verdict leaves an object in place. Each value
// is the contract's literal, so a frontend can report it as it stands. The
// empty value means proceed.
type SkipReason string

// The reasons a delete verdict skips an object.
const (
	// SkipSafetyExcluded: the kind is one OPM never deletes ([SafetyExcluded]).
	SkipSafetyExcluded SkipReason = "safety-excluded"
	// SkipAlreadyAbsent: the read found no live object.
	SkipAlreadyAbsent SkipReason = "already-absent"
	// SkipNotOPMManaged: the live object's managed-by label is not an OPM
	// runtime's value.
	SkipNotOPMManaged SkipReason = "not-opm-managed"
	// SkipOwnerMismatch: the live object belongs to another module instance.
	SkipOwnerMismatch SkipReason = "owner-mismatch"
	// SkipAdoptedElsewhere: the live object's adopt annotation names another
	// module instance, which is taking the object over.
	SkipAdoptedElsewhere SkipReason = "adopted-elsewhere"
	// SkipMarkedKeep: the object is the instance's own, and its keep
	// annotation holds it ([MarkedKeep]).
	SkipMarkedKeep SkipReason = "marked-keep"
)

// DeleteInput is what [CanDelete] judges.
type DeleteInput struct {
	// Object names the object to delete.
	Object Object
	// Live is the object as the caller read it, nil when the read found
	// nothing. CanDelete does not change it.
	Live *unstructured.Unstructured
	// InstanceUUID is the deleting instance's UUID. Empty disables the owner
	// comparison, as does a live object without a UUID label. Empty never
	// matches an adopt annotation, so any non-blank adopt annotation then
	// names another instance.
	InstanceUUID string
}

// DeleteVerdict is the outcome of [CanDelete]: proceed, or skip with a
// reason.
type DeleteVerdict struct {
	// Skip is the reason the object is left in place; empty means proceed.
	Skip SkipReason
	// Message words the skip for a user; empty on proceed.
	Message string
	// UID is the judged live object's UID, set on proceed.
	UID types.UID
	// ResourceVersion is the judged live object's resourceVersion, set on
	// proceed. A caller that wants the strict precondition adds it to
	// [DeleteVerdict.Preconditions] itself.
	ResourceVersion string
}

// Proceed reports whether the object may be deleted.
func (v DeleteVerdict) Proceed() bool { return v.Skip == "" }

// Owned reports whether the object is the instance's own: it may be deleted,
// or only its keep annotation holds it. A caller that wants to know whose the
// object is, and deletes nothing, asks this and not [DeleteVerdict.Proceed].
func (v DeleteVerdict) Owned() bool { return v.Proceed() || v.Skip == SkipMarkedKeep }

// Preconditions returns the DELETE precondition for the judged object: its
// UID, and no resourceVersion, since any writer touching the object between
// the read and the DELETE (a status update, a finalizer) would fail a
// resourceVersion precondition. It returns nil when the verdict skips or the
// judged object had no UID, because a precondition on an empty UID never
// matches.
func (v DeleteVerdict) Preconditions() *metav1.Preconditions {
	if !v.Proceed() || v.UID == "" {
		return nil
	}
	uid := v.UID
	return &metav1.Preconditions{UID: &uid}
}

// CanDelete decides whether a frontend may delete one object. It checks, in
// order, and stops at the first match: a safety-excluded kind skips, whatever
// the live object; a missing live object skips as already absent; a live
// object OPM does not manage skips, and nothing lifts that; a live object whose UUID
// label and the instance's UUID are both set and differ skips as another
// instance's; a live object whose adopt annotation (opmodel.dev/adopt)
// is set and does not name this instance skips as adopted elsewhere, so an
// instance never deletes an object it let go of (enhancement 0012); a live object
// that the keep annotation (opmodel.dev/keep) holds skips as marked to stay,
// see [MarkedKeep]; otherwise it proceeds. The mark is judged last, so that
// reason also says that the object is the instance's own. An object already
// being deleted proceeds, marked or not, since deleting it again changes
// nothing and the mark cannot stop that delete.
func CanDelete(in DeleteInput) DeleteVerdict {
	obj := in.Object
	if SafetyExcluded(obj.Group, obj.Kind) {
		return skip(SkipSafetyExcluded, obj.String()+" is a "+obj.Kind+", which OPM never deletes; left in place")
	}
	if in.Live == nil {
		return skip(SkipAlreadyAbsent, obj.String()+" no longer exists")
	}
	if !opmManaged(in.Live) {
		return skip(SkipNotOPMManaged, obj.String()+" is not managed by OPM; left in place")
	}
	if u := liveUUID(in.Live); u != "" && in.InstanceUUID != "" && u != in.InstanceUUID {
		return skip(SkipOwnerMismatch, obj.String()+" belongs to module instance "+u+", not this one; left in place")
	}
	if a := adoptAnnotation(in.Live); a != "" && a != in.InstanceUUID {
		return skip(SkipAdoptedElsewhere, obj.String()+" is being adopted by module instance "+a+", not this one; left in place")
	}
	if in.Live.GetDeletionTimestamp() == nil && MarkedKeep(in.Live.GetAnnotations()) {
		return skip(SkipMarkedKeep, obj.String()+" is marked with "+labels.AnnotationKeep+"; left in place")
	}
	return DeleteVerdict{UID: in.Live.GetUID(), ResourceVersion: in.Live.GetResourceVersion()}
}

func skip(r SkipReason, msg string) DeleteVerdict {
	return DeleteVerdict{Skip: r, Message: msg}
}
