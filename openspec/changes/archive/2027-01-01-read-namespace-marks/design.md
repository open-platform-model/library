## Context

The controller will watch namespaces and the cli will read one, each with its own client. What they share is the meaning of the two annotations. The package `opm/k8s/labels` already holds the vocabulary that both read, and it imports only the standard library.

## Research & Decisions

### Where the meaning is
**Context**: The reading is a few lines, and two programs need it.
**Explored**: A copy in each frontend, a new package, and `opm/k8s/labels`.
**Decision**: Beside the keys in `opm/k8s/labels`.
**Rationale**: Two copies would differ one day, and here a difference means that the cli promises that objects stay and the controller deletes them. A package of its own for two functions would only be one more import.

### The values
**Context**: Kubernetes stores any text as the value of an annotation, so OPM cannot refuse one.
**Explored**: Reading every value but `false` as true, reading other spellings such as `True`, ignoring a value that is not known, and taking the careful side.
**Decision**: Only `true` and `false` are allowed. Any other value suspends, or keeps, and is returned so that a frontend can report it as an error.
**Rationale**: There is one spelling and nothing to guess. A typing error lets no change and no deletion through. What stayed by mistake is quickly deleted, and what was deleted does not come back.

### Invalid is a field of its own
**Context**: `kubectl annotate namespace shop opmodel.dev/suspend=` stores an empty value.
**Explored**: One text field that is not empty when the value is wrong, and a boolean beside the text.
**Decision**: A boolean `Invalid` beside `Written`.
**Rationale**: With the text field alone, an empty value would look allowed.

### What combines the settings
**Decision**: The library does not combine a mark with a setting of the app or a default.
**Rationale**: The default is a launch parameter of the controller, and the cli reads the result from the status of the app. Only one program combines them.

## Interface

```go
package labels

const (
	AnnotationSuspend = "opmodel.dev/suspend"
	AnnotationPrune   = "opmodel.dev/prune"
)

type NamespaceMark struct {
	Set     bool
	Value   bool
	Invalid bool
	Written string
}

func SuspendMark(annotations map[string]string) NamespaceMark
func PruneMark(annotations map[string]string) NamespaceMark
```

When the mark is not set, the whole value is the zero value.

## Risks

- A frontend that reads `Value` without `Set` takes a missing prune mark for "no". The doc comment of the type says that `Value` counts only when `Set` is true.
