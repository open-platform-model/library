# Design

## Research & Decisions

### How the entry in the way is found

**Context**: the API server names the field that failed, not the manager whose field made it fail.
**Explored**: the answers of an API server to each of these edits.
**Decision**: the type of the cause and the field below the last list decide.

| Cause | What is taken |
| --- | --- |
| Required, the name of a Service port | a held port that the render does not have and that lacks the name |
| NotFound | a held entry that the render does not have and whose field has the value the answer names |
| Invalid that names another field between backticks | the one of the two fields that the render does not set, when it sets the other |
| Forbidden with "more than 1" | the fields beside it that are objects and that the render does not set, when it sets exactly one |

**Rationale**: a Forbidden without these words is a mistake in the render, for example a hook in an init container. Taking the neighbours then would take changes by hand that are not in the way.

### A cause that follows from another one

**Context**: a volume with two sources is dropped by the validation, so the answer also says that the mount of it finds no volume.
**Decision**: a NotFound that names the key of an entry in which something is taken for another cause does not stop the takeover.

### Any other required value

**Context**: a render with a mistake, such as a probe without a kind, gets the same type of cause, and an entry that was added by hand lacks the field too.
**Decision**: only the name of a Service port is answered. The answer of the API server does not tell which entry is meant.

### A node port that is there twice

**Context**: the API server finds this only when it reserves the port, and answers with an internal error that has a message and no cause.
**Decision**: the message is read as a duplicate value of the node port. Two ports collide in a node port or a host port only when they have the same protocol and the same host address.

### A cause in a container that the render does not have

**Context**: a container added by hand can mount a volume that the next version drops. The answer names the container by its index in the merged object, which nothing else shows.
**Decision**: the places that the answer names and the entries that were found are counted for each kind of cause. With fewer entries than places there is no action, so that no ownership moves for an apply that stays refused.

### A mistake in the render

**Decision**: no action when the render makes the mistake itself: it has two entries that lack the value, names the missing volume, or sets two of the fields. The apply would stay refused.

### A nameless port that got a name

**Context**: `kubectl` replaced a nameless Service port by one with a name. The answer then asks for the name of the port of the render.
**Decision**: no action. The answer is the same for a second port that was added on purpose, and that one stays. The live object could tell the two apart, but the first-party catalog names every port, so the case does not pay for a rule of its own.

### A limit below a request

**Decision**: no action. The answer names no field between backticks, and the limit can be meant.
