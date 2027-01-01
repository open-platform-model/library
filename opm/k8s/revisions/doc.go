// Package revisions holds the rules for the list of the versions of an
// instance that its record remembers: what adds an entry, which one is
// dropped, and when one counts as seen healthy.
//
// The cli and the controller both write that list, each for the instances it
// looks after, and an instance can move between them. So both use these rules.
//
// A [Revision] holds the module, its version and the values, and no objects: a
// published version never changes, so the objects are built again from it.
//
// The package reads no cluster and no clock, builds nothing and keeps no wire
// shape: a frontend maps the entries to its own type. The values are those of
// a user and can hold a secret, so nothing here returns them in a message.
package revisions
