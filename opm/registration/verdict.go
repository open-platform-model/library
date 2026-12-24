package registration

// Reason is why a claim is refused. The values are the condition reasons a
// claim reports.
type Reason string

const (
	// ReasonCatalogWrongKind: the claimed artifact resolved and is not a
	// catalog.
	ReasonCatalogWrongKind Reason = "CatalogWrongKind"
	// ReasonCatalogUnresolved: the claimed coordinate could not be resolved.
	ReasonCatalogUnresolved Reason = "CatalogUnresolved"
	// ReasonProvidesMismatch: the listed contracts are not exactly the ones
	// the catalog implements.
	ReasonProvidesMismatch Reason = "ProvidesMismatch"
	// ReasonBuildIncompatible: the catalog requires a shared module at a build
	// the platform did not resolve to.
	ReasonBuildIncompatible Reason = "BuildIncompatible"
	// ReasonDuplicateClaim: another claim holds the catalog.
	ReasonDuplicateClaim Reason = "DuplicateClaim"
	// ReasonContractSubscribed: a subscribed catalog already provides a
	// claimed contract.
	ReasonContractSubscribed Reason = "ContractSubscribed"
	// ReasonContractClaimed: another active claim already provides a claimed
	// contract.
	ReasonContractClaimed Reason = "ContractClaimed"
)

// Verdict is the judgement on one claim. The zero Verdict is not an
// acceptance: it is what accompanies an error.
type Verdict struct {
	// Accepted reports that the claim passed every rule.
	Accepted bool

	// Reason and Message say why a claim is refused, and are empty for an
	// accepted one. Message names what failed and the value that failed it.
	Reason  Reason
	Message string
}

func refuse(reason Reason, message string) Verdict {
	return Verdict{Reason: reason, Message: message}
}
