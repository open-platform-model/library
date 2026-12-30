# Design

## Research & Decisions

### How the entry in the way is found

**Context**: the API server names the field that failed, not the manager whose field made it fail.
**Explored**: the answers of an API server to each of these edits.
**Decision**: the type of the cause and the field below the last list decide.

| Cause | What is taken |
| --- | --- |
| Required | a held entry that the render does not have and that lacks the field |
| NotFound | a held entry that the render does not have and whose field has the value the answer names |
| Invalid, Forbidden, the render does not set the field | the field, where it is held |
| Invalid, the render sets the field | the neighbour the answer names between backticks, when the render does not set it |
| Forbidden with "more than 1", the render sets the field | the neighbours that are objects and that the render does not set |

**Rationale**: a Forbidden without these words is a mistake in the render, for example a hook in an init container. Taking the neighbours then would take changes by hand that are not in the way.

### A cause that follows from another one

**Context**: a volume with two sources is dropped by the validation, so the answer also says that the mount of it finds no volume.
**Decision**: a NotFound that names the key of an entry in which something is taken for another cause does not stop the takeover.

### A limit below a request

**Decision**: no action. The answer names no field between backticks, and the limit can be meant.
