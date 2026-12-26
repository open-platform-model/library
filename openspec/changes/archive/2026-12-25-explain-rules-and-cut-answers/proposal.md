# Proposal

## Why

Some findings leave out the one thing a user needs. The words of a rule read "(not shown)" beside the values, a refused choice does not say what it accepts, one missing line in a mount gives a finding for every volume source, and a registry answer that is cut or is a web page reads as a wrong import path.

## What Changes

- A finding hides values and keeps the words of the rule.
- A rule that wants one of several fields gives one finding.
- A refused choice of a component lists its constants.
- A broken JSON file and a number that cannot be read say why.
- A cut answer, a web page and a damaged file of the module graph are typed fetch failures.

## User stories

- As an instance owner, I want an error to say what is accepted, so that I can fix it without reading the catalog.
- As an operator, I want a broken connection to read as one, so that I do not search my imports.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `error-findings`: what a finding shows.
- `fetch-error-classification`: cut and foreign answers.

## Enhancement

None.

## Impact

- Packages: `opm/errors`.
- SemVer: no Go API changes. A MINOR release.
- Downstream: cli and opm-controller print the new sentences and see more typed fetch errors.
