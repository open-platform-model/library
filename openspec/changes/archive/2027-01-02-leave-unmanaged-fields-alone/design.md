# Design

## Context

Server-side apply makes the applying manager own each field that it sends, and removes a field that it owned and no longer sends, unless another manager holds it. So a field is left alone in one of two ways: send the live value, or send nothing while somebody else holds it.

## Research & Decisions

### Send the live value, or leave the field out

**Context**: Both keep the value. They differ in what happens next.
**Explored**: On an API server, one manager applied an image, and a second one sent the same value. The next apply of the first was refused with a conflict. When the second left the field out, the value stayed over two applies, and the first could change it.
**Decision**: A field that another program holds is left out. Every other field is sent with the live value. In a field with fields below it, each of them is judged by itself.
**Rationale**: Nobody gets a conflict, and a value that an autoscaler changed since the read is not put back.

Two holders do not count as another program. A field manager of `kubectl` is one that a frontend takes over when it undoes hand edits, and a field that was left out would then go away. The manager `before-first-apply` stands for the time before server-side apply, and frontends clean it up. For annotations that begin with `opmodel.dev/`, `kubectl` does count: a frontend never takes them over, and OPM writes none that the module does not set.

**Limit**: When the other program lets go of the field, the value goes with it, and it falls back to the default of Kubernetes. The next apply of OPM takes that for the value of the cluster. Whoever removes such a program takes the line away first.

### A field is written by name

**Context**: A position such as `containers[0]` names the wrong container as soon as another one is put in front.
**Decision**: The form is the one of the API server in a conflict. Keys of a list entry stand in brackets, in any order. A position and a JSON pointer are reported and not followed.
**Rationale**: It can be copied from a message, and it keeps its meaning.

A key with dots cannot be split from its text alone. The keys that are in the live and the rendered object decide. Where two readings name a field, the line is reported.

### A field that the live object does not have

**Context**: It was removed by hand, or the object never had it. Nothing in the object tells the two apart.
**Decision**: The field is left out, so it stays absent. When the list entry around it does not exist either, the entry is new, and the value of the module counts.
**Rationale**: The annotation says that the cluster decides. A new container without its image would be refused.
**Limit**: When Kubernetes requires a field that the live object lacks, for example after a new version of a custom resource definition, the apply is refused and names the field. Taking the line away repairs it.

### Fields that depend on each other

**Context**: Every field that is not named is as rendered. So a named field can meet a rendered one that Kubernetes does not allow beside it: the value of a variable that the module takes from a Secret, or the update strategy `Recreate` beside the settings of a rolling update.
**Limit**: The apply is refused and names both. When a frontend undoes hand edits, a variable can also end up empty, because the source that was set by hand goes and its named value is not there. The verdict names the field as different in each case. Naming the whole, such as `.spec.strategy` or the variable, repairs it.

A few maps are owned as a whole, such as a node selector. When another program holds one, a line names one key and the module renders a second one, sending the map takes it from that program. Naming the whole map avoids it, and that is also what Kubernetes prints in a conflict.

### An entry that the module drops

**Decision**: When a new version no longer has a container that only OPM holds, a line for its image does not keep it.
**Rationale**: What would be left is a container with a name and an image, without its ports and limits. A line for the whole entry keeps it.

### Ownership that cannot be read

**Decision**: The live value is sent. A managed-fields entry of another API version than the object is not used, because its paths can have other names.
**Rationale**: The value stays for sure. At worst OPM holds the field too. A live object of another API version than the render cannot be compared at all, so every line is reported.

### Secrets

**Context**: The API server writes `stringData` into `data` and reports no conflict, so an apply of `stringData` overwrites a key without a word.
**Decision**: A line for a key under `data` or `stringData` means the stored key. The live value is sent under `data`, and the key leaves `stringData`.

### What counts as a difference

**Decision**: A value that the API server filled in and no manager holds is none, and neither is another way to write the same quantity under `limits`, `requests`, `sizeLimit`, `hard` or `capacity`.
**Rationale**: Otherwise OPM would name a whole block, such as `.resources`, on each apply for ever.
