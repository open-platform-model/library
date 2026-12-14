# Who reads the result of ValidateConfigDetailed

Read on 2026-12-14. The question: does any code read the merged CUE value that
`Kernel.ValidateConfigDetailed` returns?

How it was read: `git grep -n ValidateConfigDetailed origin/main` in each repo, then each hit by
eye. The archive folders of OpenSpec are left out.

## Library, at `6e9dfcc3` (release 1.0.0-beta.12)

Production code: one definition, `opm/kernel/validate.go`, and no caller. The kernel's own
acquire and synthesis paths call the unexported helpers `validateCompiled` and `validateValues`
and drop the value at every call (`opm/kernel/acquire.go`, three calls; `opm/kernel/synth.go`,
one call). `opm/helper` does not call the method.

Tests: 16 call sites in `opm/kernel` keep the value. What each one proves with it:

| Test file | Call sites | What the value proves |
| --- | --- | --- |
| `validate_test.go` | 9 | Eight check only that the value exists (or, for no values, that it does not). One reads `replicas` to show that two sources were merged. |
| `kernel_test.go` | 1 | Reads `name` from the merged value. |
| `source_loader_test.go` | 3 | Reads fields to show that a top-level `values:` field is unwrapped, that a flat file is validated whole, and that the bytes loaded are the bytes compiled. |
| `registry_client_test.go` | 1 | Reads `sentinel` to show that an import of a values file resolved through the kernel's registry. |
| `source_registry_test.go` | 1 | The same, for the registry option. |
| `flow_integration_test.go` | 1 | Checks only that the value exists. |

The other call sites in the tests of `opm/kernel` drop the value already.

## How a test proves the same fact without the value

A probe ran against the method as it is today (`probe_test.go.txt` beside this file; it passed,
and it is not part of the change). It shows three ways, and one trap:

- **A field is set by a source.** The schema gives the field a type and no value
  (`image: string`). The check for concreteness then passes only when a source sets the field.
- **A field holds one exact value.** The test passes the expected value as one more source
  (`replicas: 1`). An equal value unifies, and another value is refused as a conflict. A
  constraint that one value satisfies does the same for a string (`image: =~"^nginx$"`).
- **The `values:` field is unwrapped.** A closed schema of the inner fields accepts the source,
  and a closed schema of the wrapped form refuses it.
- **The trap.** A schema that pins the value itself (`{ replicas: 1, image: "nginx" }`) is
  concrete already, so it passes when a source is missing. A test must not prove presence that
  way.

## The cli, at `c8d62cc8` (release 1.0.0-beta.15)

Production code, two call sites, both drop the value:

- `internal/cmd/module/vet.go`: `if _, cfgErr := k.ValidateConfigDetailed(configSchema, sources); cfgErr != nil`
- `internal/workflow/render/module.go`: `_, err := k.ValidateConfigDetailed(configSchema, sources)`

Tests, four call sites. Two drop the value (`internal/cmdutil/output_test.go`,
`internal/workflow/render/validation_test.go`). Two read one field of it:

- `internal/workflow/render/module_test.go`: reads `replicas` to show that the debug values of a
  module reached the source.
- `internal/workflow/render/render_test.go`: reads `replicas` to show that the top-level
  `values:` field of a values file is unwrapped.

Both can pass the expected value as one more source, as the probe above shows.

## The controller, at `f444669f` (release 1.0.0-beta.11)

No call. The renderer once checked `spec.values` with this method before synthesis; the live
tree holds no call, and only archived changes name it. A comment in the library test
`opm/kernel/required_config_test.go` still says that the controller makes the check.

## The portal

No call.

## Finding

No production code in the library or in a frontend reads the returned value. Tests read it in
18 places (16 in the library, 2 in the cli), and each of those facts can be proven through the
schema, the sources and the returned error.
