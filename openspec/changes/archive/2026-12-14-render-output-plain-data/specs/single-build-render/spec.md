# Spec Delta

## ADDED Requirements

### Requirement: Each rendered object is its JSON export

`Render` SHALL return each rendered object as the JSON that CUE exports for it, in `Compiled.JSON`: one object for a struct output and one for each item of a list output, in list order. The JSON SHALL keep the order of the fields as the build emits them and the literal form of each number. `Render` SHALL make the JSON before it returns.

#### Scenario: A rendered object carries its JSON

- **WHEN** a render of one struct output and one list output of two items succeeds
- **THEN** the result holds three objects, and the `JSON` of each is the JSON export of its object

#### Scenario: The JSON keeps the field order of the build

- **WHEN** an output emits the field `b` before the field `a`
- **THEN** the JSON of the object holds `b` before `a`

#### Scenario: A number keeps its literal form

- **WHEN** an output holds the float `1.0` and an integer of 30 digits
- **THEN** the JSON holds `1.0` and all 30 digits

### Requirement: An output that does not export fails the render

When the output of a matched pair passes the concreteness check and CUE cannot export it to JSON, `Render` SHALL fail with a transform error that names the component and the transformer of the pair, and SHALL return no object.

#### Scenario: A failed export names its pair

- **WHEN** the decode of a render meets an output that CUE cannot export to JSON
- **THEN** the render fails with a transform error that names the component and the transformer of the pair, and its cause says that the export to JSON failed

### Requirement: The result of a render holds no CUE value

No type that a caller can reach from the result of `Render` (`RenderResult`, its diagnostics and each `Compiled`) SHALL be a type of the CUE SDK, so a held result keeps no CUE build alive.

#### Scenario: The result reaches no CUE type

- **WHEN** the fields of `RenderResult` are walked through each struct, pointer, slice and map
- **THEN** no field has a type that the CUE SDK declares

## MODIFIED Requirements

### Requirement: Compiled is declared in opm/kernel only

`Compiled` SHALL be declared in `opm/kernel`, beside the verb that produces it, with exactly the fields `JSON []byte`, `Instance`, `Component` and `Transformer`; no other package under `opm/` SHALL declare a compiled-output type.

#### Scenario: One compiled-output type

- **WHEN** a consumer inspects the packages under `opm/`
- **THEN** `Compiled` is declared in `opm/kernel` only and no `opm/core` package exists

#### Scenario: Compiled holds four fields

- **WHEN** the fields of `Compiled` are listed
- **THEN** they are `JSON` of type `[]byte` and the strings `Instance`, `Component` and `Transformer`, and no other field

### Requirement: Each render creates a fresh context, evaluates once and shares no built value

`Render` SHALL create a fresh `cue.Context` for the render, evaluate the staged render module exactly once with it, and release its own references to it when `Render` returns; the returned result holds no reference to that build. No built value SHALL be shared between renders, and the render SHALL NOT use any long-lived context.

#### Scenario: Repeated renders share nothing

- **WHEN** `Render` is invoked twice with the same inputs
- **THEN** each invocation stages, builds and decodes independently, and the results are byte-identical

#### Scenario: Concurrent renders share the synthetic root

- **WHEN** several goroutines build render modules staged under the same synthetic root at the same time
- **THEN** every build succeeds with the same result as a sequential build, and the race detector reports nothing
