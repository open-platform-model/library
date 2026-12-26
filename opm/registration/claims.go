package registration

import (
	"slices"
	"strings"
)

// catalogHolder returns the name of the claim that holds the judged claim's
// catalog, or the empty string when the judged claim is the holder. The holder
// is the claim created first, ties broken by name. Both are immutable, so the
// decision does not depend on which claim is judged first.
//
// A claim competes for the catalog it names, and also for the one it
// contributes to the platform: an edit that moves a claim to another catalog
// frees the old one only once the edit is judged.
func catalogHolder(claim Claim, others []Claim) string {
	holder := claim
	for _, other := range others {
		named := other.Catalog == claim.Catalog ||
			(other.Contributes != nil && other.Contributes.Catalog == claim.Catalog)
		if other.Name == claim.Name || other.Released || !named {
			continue
		}
		if older(other, holder) {
			holder = other
		}
	}
	if holder.Name == claim.Name {
		return ""
	}
	return holder.Name
}

// older reports whether a holds a catalog ahead of b.
func older(a, b Claim) bool {
	if a.Created.IsZero() != b.Created.IsZero() {
		return b.Created.IsZero()
	}
	if a.Created.Equal(b.Created) {
		return a.Name < b.Name
	}
	return a.Created.Before(b.Created)
}

// leavingCatalogs returns the catalogs the platform took from a claim and the
// next one will not carry. They are still in its provider count, but they are
// no second provider.
func leavingCatalogs(in Input) map[string]bool {
	leaving := map[string]bool{}
	for _, path := range in.HeldCatalogs {
		leaving[path] = true
	}
	for _, path := range in.Subscriptions {
		delete(leaving, path)
	}
	for _, other := range in.Others {
		if other.Name != in.Claim.Name && other.Contributes != nil {
			delete(leaving, other.Contributes.Catalog)
		}
	}
	return leaving
}

// contributedCatalogs maps each catalog the platform holds from another claim
// to that claim's name, the lowest name first. It is in the provider count, and
// it is no subscription of the platform.
func contributedCatalogs(in Input) map[string]string {
	held := map[string]bool{}
	for _, path := range in.HeldCatalogs {
		held[path] = true
	}
	for _, path := range in.Subscriptions {
		delete(held, path)
	}
	from := map[string]string{}
	for _, other := range in.Others {
		if other.Name == in.Claim.Name || other.Contributes == nil || !held[other.Contributes.Catalog] {
			continue
		}
		if name, ok := from[other.Contributes.Catalog]; !ok || other.Name < name {
			from[other.Contributes.Catalog] = other.Name
		}
	}
	return from
}

// subscribedContract returns the first claimed contract that another enabled
// registry entry provides, with that entry's key, or two empty strings.
//
// providers maps a contract FQN to the sorted registry keys providing it. A
// registry key is the catalog module path with its major, so ownCatalog
// matches the claim's own entry and nothing else. That entry is skipped: an
// accepted claim's catalog is an entry of the platform it is judged against
// next, and it must not be refused for what it provides itself. An entry in
// leaving is skipped too: a claim that moves to another catalog meets its old
// one there. An entry in contributed comes from a claim and is judged as one.
func subscribedContract(
	provides []string,
	providers map[string][]string,
	ownCatalog string,
	leaving map[string]bool,
	contributed map[string]string,
) (contract, entry string) {
	for _, fqn := range slices.Sorted(slices.Values(provides)) {
		for _, held := range providers[fqn] {
			if held == ownCatalog || leaving[held] || contributed[held] != "" {
				continue
			}
			return fqn, held
		}
	}
	return "", ""
}

// contributedContract returns the first claimed contract that a catalog of
// another claim provides on the platform, with that claim's name, or two empty
// strings. It finds a holder whose provider is not serving now.
func contributedContract(
	provides []string,
	providers map[string][]string,
	ownCatalog string,
	contributed map[string]string,
) (contract, holder string) {
	for _, fqn := range slices.Sorted(slices.Values(provides)) {
		for _, entry := range providers[fqn] {
			if name := contributed[entry]; name != "" && entry != ownCatalog {
				return fqn, name
			}
		}
	}
	return "", ""
}

// claimedContract returns the first claimed contract that another active claim
// provides, with that claim's name, or two empty strings. An inactive claim
// has never served, so it holds nothing. Claims are walked in name order and
// contracts in sorted order.
func claimedContract(claim Claim, others []Claim) (contract, holder string) {
	claimed := slices.Sorted(slices.Values(claim.Provides))

	active := make([]Claim, 0, len(others))
	for _, other := range others {
		if other.Name != claim.Name && other.Active && !other.Released {
			active = append(active, other)
		}
	}
	slices.SortFunc(active, func(a, b Claim) int { return strings.Compare(a.Name, b.Name) })

	for _, other := range active {
		for _, fqn := range claimed {
			if slices.Contains(other.Provides, fqn) {
				return fqn, other.Name
			}
		}
	}
	return "", ""
}
