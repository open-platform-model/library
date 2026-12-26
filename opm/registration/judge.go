package registration

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/open-platform-model/library/opm/catalog"
	"github.com/open-platform-model/library/opm/platform"
)

// Input is everything [Judge] decides from.
type Input struct {
	// Claim is the claim to judge.
	Claim Claim

	// Catalog is the acquired catalog the claim names. A failed acquisition is
	// judged by [AcquisitionRefusal] instead.
	Catalog *catalog.Catalog

	// Platform is the built platform the claim would join.
	Platform *platform.Platform

	// Requirements is what that platform's module resolved to: major-qualified
	// module path to version, as [PlatformRequirements] reads it. An empty
	// version is a path a local replacement serves.
	Requirements map[string]string

	// Subscriptions lists the catalog paths the platform subscribes to and has
	// enabled.
	Subscriptions []string

	// Others lists the stored claims. An entry with the judged claim's name is
	// skipped, so the whole list may be passed.
	Others []Claim

	// HeldCatalogs lists the catalog paths the platform in Platform took from
	// claims. One that no subscription and no other claim carries leaves the
	// next platform, so it is no second provider of a contract. One that
	// another claim contributes, and no subscription carries, refuses as that
	// claim's and not as a subscription.
	HeldCatalogs []string
}

// Judge decides one claim. It returns an error, and the zero Verdict, when no
// verdict can be reached: the catalog, the requirements or the platform is
// missing, or the platform's providers cannot be read. A rule that refuses
// before the platform is read refuses without one. See the package
// documentation for the rule order.
func Judge(in Input) (Verdict, error) {
	if in.Catalog == nil {
		return Verdict{}, errors.New("no verdict: the input holds no catalog")
	}
	if verdict, refused := ProvidesRefusal(in.Claim, in.Catalog); refused {
		return verdict, nil
	}

	if in.Requirements == nil {
		return Verdict{}, errors.New("The generated platform's resolution could not be read: none was given") //nolint:staticcheck // the message a claim reports
	}
	msg, err := buildIncompatibility(in.Catalog, in.Requirements)
	if err != nil {
		return Verdict{}, err
	}
	if msg != "" {
		return refuse(ReasonBuildIncompatible, msg), nil
	}

	if holder := catalogHolder(in.Claim, in.Others); holder != "" {
		return refuse(ReasonDuplicateClaim, fmt.Sprintf(
			"Claim %s already holds provider catalog %s; remove one of the two claims",
			holder, in.Claim.Catalog)), nil
	}

	// Which enabled registry entries provide a contract is the built
	// platform's own count, the one a render refuses on; it is never recounted
	// here.
	if in.Platform == nil {
		return Verdict{}, errors.New("The generated platform's contract providers could not be read: no platform has been built") //nolint:staticcheck // the message a claim reports
	}
	inventory, err := in.Platform.Contracts()
	if err != nil {
		return Verdict{}, fmt.Errorf("The generated platform's contract providers could not be read: %w", err) //nolint:staticcheck // the message a claim reports
	}
	contributed := contributedCatalogs(in)
	if contract, entry := subscribedContract(
		in.Claim.Provides, inventory.ProvidedBy, in.Claim.Catalog, leavingCatalogs(in), contributed,
	); contract != "" {
		return refuse(ReasonContractSubscribed, fmt.Sprintf(
			"Contract %s is already provided by subscribed catalog %s; a contract has exactly one provider, "+
				"so disable that subscription or withdraw this claim",
			contract, entry)), nil
	}

	if contract, holder := claimedContract(in.Claim, in.Others); contract != "" {
		return refuse(ReasonContractClaimed, fmt.Sprintf(
			"Contract %s is already provided by active claim %s; a contract has exactly one provider, "+
				"so remove one of the two providers",
			contract, holder)), nil
	}

	if contract, holder := contributedContract(
		in.Claim.Provides, inventory.ProvidedBy, in.Claim.Catalog, contributed,
	); contract != "" {
		return refuse(ReasonContractClaimed, fmt.Sprintf(
			"Contract %s is already provided by claim %s, whose catalog the platform holds; a contract has exactly "+
				"one provider, so remove one of the two providers",
			contract, holder)), nil
	}

	return Verdict{Accepted: true}, nil
}

// ProvidesRefusal is the first rule of [Judge] by itself, for a caller that
// runs a check of its own between it and the others. The claim is refused when
// the contracts re-derived from the catalog are not exactly the ones it lists,
// or cannot be derived; the second result then reports true. A subset is not
// accepted: the remainder would be reported as unfulfilled with no sign that
// the provider withheld it.
func ProvidesRefusal(claim Claim, cat *catalog.Catalog) (Verdict, bool) {
	derived, err := cat.Provides()
	if err != nil {
		return refuse(ReasonProvidesMismatch,
			fmt.Sprintf("Claimed catalog's provider contracts could not be derived: %v", err)), true
	}

	want := slices.Sorted(slices.Values(claim.Provides))
	got := slices.Sorted(slices.Values(derived))
	if slices.Equal(want, got) {
		return Verdict{}, false
	}
	return refuse(ReasonProvidesMismatch, fmt.Sprintf(
		"Claim lists provider contracts [%s] but the catalog implements [%s]; acceptance requires them to match exactly",
		strings.Join(want, ", "), strings.Join(got, ", "))), true
}
