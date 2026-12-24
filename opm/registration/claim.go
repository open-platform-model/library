package registration

import "time"

// Claim is one transformer registration, in the terms the rules read.
type Claim struct {
	// Name is the claim's cluster-wide name.
	Name string

	// Catalog is the major-qualified module path of the claimed catalog, and
	// Version the version the claim names, as written.
	Catalog string
	Version string

	// Provides lists the contract FQNs the claim says its catalog implements.
	Provides []string

	// Created is when the claim was stored. It decides which of two claims
	// holds a catalog. The zero time means "not stored yet", which is younger
	// than every stored claim.
	Created time.Time

	// Contributes is the catalog build the platform takes from the claim now,
	// which can differ from Catalog and Version while an edit is not judged.
	// It is nil when the platform takes none. [Judge] reads it on the other
	// claims only.
	Contributes *Build

	// Active reports that the claim's provider is serving, so the claim holds
	// its contracts. [Judge] reads it on the other claims only.
	Active bool

	// Released reports a claim that is being deleted with nothing holding the
	// deletion back: it competes for no catalog and holds no contract. A claim
	// whose deletion is blocked is not released. [Judge] reads it on the other
	// claims only.
	Released bool
}

// Build is one published catalog build: a major-qualified module path and a
// version.
type Build struct {
	Catalog string
	Version string
}
