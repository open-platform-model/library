## Why

The errors of the kernel are hard to read. They name schema definitions and staging directories, repeat one mistake for every branch of a disjunction, and can name no field. Each frontend words them in its own way.

## What Changes

- `errors.Explain` in `opm/errors` reads any error of the kernel as findings in plain data: the field in the user's terms, a message in simple words, the positions in the user's files and, apart from them, the positions inside published modules.
- No finding quotes a value of a field that the module marks as secret.
- The in-memory directory of a published module has a spelling that can be read back as module and version.
- `docs/getting-started.md` describes the function and the upgrade.

## User stories

- As a user, I want a refusal that names my field and says what is wrong, so that I can fix it without knowing how the tool works.
- As a user, I want one line for each mistake, so that I am not lost in repeated text.

## Capabilities

### New Capabilities

- `error-findings`: the findings that `Explain` gives.

### Modified Capabilities

- `config-validation`: the library has one reading of errors, and still no printer.

## Impact

**SemVer: MINOR.** Types and one function are added to `opm/errors`. No signature and no error chain changes. Downstream: `cli` and `opm-controller` can drop their own walk of the CUE errors.

## Enhancement

None.
