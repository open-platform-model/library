## Context

Both frontends ask `ownership.CanDelete` before each delete of an inventory entry, through `lifecycle.Advance`. A new reason there reaches the delete of an instance and the prune after an apply in both, with no change of how they call it. A delete that a frontend does to create the object again does not go through the verdict. There the frontend asks `MarkedKeep` itself.

## Research & Decisions

### Where the rule is
**Context**: Two frontends delete objects, and they have to keep the same ones.
**Explored**: A check in each frontend, a field in the inventory, and the delete verdict.
**Decision**: The delete verdict reads the annotation of the live object.
**Rationale**: Two copies would differ one day, and here a difference deletes data. A field in the inventory would not see a mark that a user sets by hand.

### When the mark is judged
**Context**: The verdict stops at the first match, so the order decides which reason a user reads.
**Explored**: Judging the mark first, and judging it last.
**Decision**: The mark is judged last.
**Rationale**: The reason `marked-keep` then also says that the object is the instance's own. A foreign object stays foreign, whatever annotation it carries.

### An object that is being deleted
**Context**: Such an object proceeds today, because deleting it again changes nothing.
**Decision**: The mark does not count for it.
**Rationale**: Nothing can stop that delete, so reporting the object as kept would be wrong.

### The values
**Context**: Kubernetes stores any text as the value of an annotation, so OPM cannot refuse one.
**Explored**: Reading every spelling of false as false, ignoring a value that is not known, and keeping the object for it.
**Decision**: `true` and `false` are allowed, in small letters. Any other value keeps the object, and `InvalidKeep` returns it.
**Rationale**: An object that stayed by mistake is quickly deleted, and a deleted one does not come back. The value is returned as written, so a frontend can show the typing error.

### A module that writes another value
**Context**: The author of a module can offer the mark as a setting that is off, and the module then renders the value `false`. An apply writes it over a mark that a user set by hand, and the next delete takes the object. A wrong value such as `False` does the same in two steps: it keeps the object, but the apply takes the annotation from the user, and the next version of the module takes the mark off.
**Explored**: Leaving it to the documentation, a warning, a value `false` that is never applied, a verdict that reads who set the mark and looks only at the value `false`, and one that looks at every other value.
**Decision**: The mark set by hand wins over every other value. `fieldowner.KeepSetByHand` reads the managed fields, and the frontend leaves the annotation out of the apply.
**Rationale**: A warning that somebody misses costs the data. A value `false` that is never applied would stop a new version of the module from taking its own mark off. The same value needs no protection, because Kubernetes then records both owners. Where the owner is not known, the mark counts as set by hand, because an object that stayed by mistake can be deleted later.

### Asking without deleting
**Context**: A frontend also asks the verdict only to learn whether an object is the instance's own, for example to decide what stays in its inventory.
**Explored**: A new input that leaves out the mark, a second function, and a method on the verdict.
**Decision**: The method `Owned` on `DeleteVerdict`.
**Rationale**: The verdict inputs carry no field whose only effect is to lift a skip (ADR-016), and one verdict answers both questions.

## Interface

```go
package labels

const AnnotationKeep = "opmodel.dev/keep"

package ownership

const SkipMarkedKeep SkipReason = "marked-keep"

func MarkedKeep(annotations map[string]string) bool

func InvalidKeep(annotations map[string]string) (value string, invalid bool)

func (v DeleteVerdict) Owned() bool

package fieldowner

func KeepSetByHand(in Input) bool
```

`CanDelete` keeps its signature. Its last check before it proceeds:

```go
if in.Live.GetDeletionTimestamp() == nil && MarkedKeep(in.Live.GetAnnotations()) {
	return skip(SkipMarkedKeep, obj.String()+" is marked with "+labels.AnnotationKeep+"; left in place")
}
```

## Risks

- A frontend that treats every skip as "not ours" drops a marked object from its inventory. `Owned` is there for that, and the package documentation says it.
- The key, the two values and the rule for any other value cannot change later: they stand in modules and on objects in clusters, and another rule would delete what a user marked.
- Whoever may change an object can stop OPM from deleting it. That holds already for the adopt annotation.
