// Package registration judges a transformer registration: a provider
// module's claim that a published catalog implements platform contracts
// (enhancement 0015). It is the one home of the rules and of their messages,
// so the frontend that accepts a claim and the frontend that asks before it
// installs one give the same answer.
//
// Everything is judged from the values the caller passes. The package reads no
// cluster and no registry: the caller acquires the claimed catalog, builds the
// platform and lists the other claims and the instances. The one read is
// [PlatformRequirements], of a platform module directory the caller names.
//
// # Verdicts
//
// [Judge] returns a [Verdict]: accepted, or refused with a [Reason] and a
// message that names what failed. An error means that no verdict can be
// reached now; a caller treats it as "wait" and never as a refusal.
//
// The rules run in one order, and a claim that fails several of them reports
// the first: the listed contracts match the catalog, the catalog is build
// compatible with the platform, no other claim holds the catalog, no
// subscribed catalog provides a claimed contract, no active claim does, and no
// catalog the platform holds from another claim does.
// Every list a message carries is sorted and every tie is broken, so a verdict
// reads the same on every call.
//
// # What stays with the caller
//
// Whether the claim came from the instance it names, when a verdict is
// recorded, whether an earlier verdict stands through a registry failure, and
// when a claim activates or may be deleted.
package registration

// The terms on which the library holds this verdict are ADR-018.
