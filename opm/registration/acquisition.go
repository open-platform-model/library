package registration

import (
	"errors"
	"fmt"
	"net/http"

	oerrors "github.com/open-platform-model/library/opm/errors"
)

// AcquisitionRefusal is the refusal of a claim whose catalog could not be
// acquired: err is what the acquisition returned. An artifact of another kind
// is an authoring problem and gets [ReasonCatalogWrongKind]; every other
// failure is a registry or coordinate problem and gets
// [ReasonCatalogUnresolved].
//
// Ask [Transient] first. A failure that passes by itself says nothing about
// the claim: a caller that asks before it installs waits, and a caller that
// holds an earlier verdict for this claim keeps it.
func AcquisitionRefusal(claim Claim, err error) Verdict {
	if errors.Is(err, oerrors.ErrWrongKind) {
		return refuse(ReasonCatalogWrongKind, fmt.Sprintf(
			"Claimed artifact %s at %s is not a catalog: %v", claim.Catalog, claim.Version, err))
	}
	return refuse(ReasonCatalogUnresolved, fmt.Sprintf(
		"Claimed catalog %s at %s could not be resolved: %v", claim.Catalog, claim.Version, err))
}

// Transient reports whether an acquisition failure passes with nothing
// changed: the library's transient registry failure ([oerrors.ErrTransient])
// or a rate limit (a 429 answer), with no typed cause in the chain that a
// retry cannot fix. A catalog the registry does not hold and a refused
// credential are answers about the claim, so they are not transient.
//
// The library does not count a 429 as ErrTransient, so the status is read
// here: a rate limit says nothing about the claim, and a registry that uses
// token authentication answers it from its token endpoint. It reads types
// only, never message text.
func Transient(err error) bool {
	if terminal(err) {
		return false
	}
	fe, ok := errors.AsType[*oerrors.FetchError](err)
	return ok && (errors.Is(err, oerrors.ErrTransient) || fe.Status == http.StatusTooManyRequests)
}

// terminal reports a typed cause that a retry cannot fix. A registry failure
// joined to one does not make it pass.
func terminal(err error) bool {
	if errors.Is(err, oerrors.ErrWrongKind) ||
		errors.Is(err, oerrors.ErrInvalidPackage) ||
		errors.Is(err, oerrors.ErrMissingRequiredField) {
		return true
	}
	if _, ok := errors.AsType[*oerrors.IdentityError](err); ok {
		return true
	}
	if _, ok := errors.AsType[*oerrors.UnresolvedDemandsError](err); ok {
		return true
	}
	_, ok := errors.AsType[*oerrors.UnmatchedComponentsError](err)
	return ok
}
