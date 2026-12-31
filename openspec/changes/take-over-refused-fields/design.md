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
| Invalid with "more than one field" | the fields in the refused one that are objects and that the render does not set, when it sets exactly one |
| Forbidden with "more than 1" | the fields beside it that are objects and that the render does not set, when it sets exactly one |

**Rationale**: a Forbidden without these words is a mistake in the render, for example a hook in an init container. Taking the neighbours then would take changes by hand that are not in the way.

### A cause that follows from another one

**Context**: a volume with two sources is dropped by the validation, so the answer also says that the mount of it finds no volume.
**Decision**: a NotFound that names a volume in which something is taken for another cause is answered by that, in every container. Nothing else is taken for it, so that a mount added by hand stays.

A probe kind or a volume source of which `kubectl` holds only a detail is incomplete after the apply, and the answer says that too. Such a cause does not stop the takeover when it is about something inside the field that is taken, in the same entry of the answer.

### What the apply removes by itself

**Context**: the API server removes a list entry that the applying manager no longer sends when nobody else holds the entry. A manager that holds only a field in it does not keep it.
**Decision**: such an entry is never in the way, and the manager of the field needs no permission. The same holds for a field that only the applying manager holds in an entry of somebody else: the entry stays, because the apply removes the field.

### The host network

**Context**: with the host network, each host port has to be the container port. The answer names only the first wrong one.
**Decision**: no action. Taking every host port that was set by hand would take right ones too.

### Any other required value

**Context**: a render with a mistake, such as a probe without a kind, gets the same type of cause, and an entry that was added by hand lacks the field too.
**Decision**: only the name of a Service port is answered. The answer of the API server does not tell which entry is meant.

### A node port that is there twice

**Context**: the API server finds this only when it reserves the port, and answers with an internal error that has a message and no cause.
**Decision**: the message is read as a duplicate value of the node port. Two ports collide in a node port or a host port only when they have the same protocol and the same host address.

### A cause in a container that the render does not have

**Context**: a container added by hand can mount a volume that the next version drops. The answer names the container by its index in the merged object, which nothing else shows.
**Decision**: the places that the answer names and the entries that were found are counted for each kind of cause. With fewer entries than places there is no action, so that no ownership moves for an apply that stays refused.

The answer hides every cause that the validation would find. **Decision**: ports that share a name with a rendered one, or that need a name, are taken in the same patch. There is no action when a rendered port has no name and another port stays beside it, because the apply would stay refused. A mistake of another kind in the render shows only in the second dry run. Then the ownership has moved, and no value has changed.

### A name or a host port set by hand on a rendered port

**Context**: the render has a port without a name, `kubectl` gave it one, and the next version uses that name for another port.
**Decision**: no action. The value was added to an entry of the render and can be meant.

### A mistake in the render

**Decision**: no action when the render makes the mistake itself: it has two entries that lack the value, names the missing volume, or sets two of the fields. The apply would stay refused.

### A nameless port that got a name

**Context**: `kubectl` replaced a nameless Service port by one with a name. The answer then asks for the name of the port of the render.
**Decision**: no action. The answer is the same for a second port that was added on purpose, and that one stays. The live object could tell the two apart, but the first-party catalog names every port, so the case does not pay for a rule of its own.

### A limit below a request

**Decision**: no action. The answer names no field between backticks, and the limit can be meant.
