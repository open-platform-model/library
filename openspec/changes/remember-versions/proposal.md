# Proposal

## Why

The record of an instance holds one version and one set of values. An apply writes over both, so nobody can bring the version back that ran before. The CLI and the controller are both going to remember earlier versions in the record, and an instance can move between them. So both have to agree what a new version is and which one is forgotten.

## What Changes

- New package `opm/k8s/revisions` with the rules for the list of earlier versions: what adds an entry, which one is dropped, and when one counts as seen healthy.

The package gets a list and returns a list. It reads no cluster, builds nothing and keeps no wire shape: each frontend maps the entries to its own type.

Not covered here: which version to go back to, a limit for the size of the list, and the question whether an apply would bring back a version that somebody left. Each comes with a change of its own.

SemVer: MINOR. One new package. No exported name changes.

Affected: `opm/k8s/revisions`. Consumers: the CLI and the controller, which use it when they take the release.

## User stories

- As an operator, I want the CLI and the controller to remember the versions of an instance by the same rules, so that its list stays true when it moves between them.

## Enhancement

None.

## Capabilities

### New Capabilities

- `instance-revisions`: the rules for the list of the versions of an instance.

## Impact

`opm/k8s/revisions`, the package map, the glossary and the docs bundle, which lists each package.
