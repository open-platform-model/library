# ADR-021: An annotation names the fields that an apply leaves alone

## Status

Accepted (2027-01-01). Reversibility: one-way after the first release. The key and the form of its lines stand in modules, in the rules of other programs and on objects in clusters.

## Context

An apply sets every field that a module renders. Sometimes another program or a person has to decide one of them: a policy gives each app five copies, or somebody holds an image back. The next apply of a frontend then puts the value of the module back. Nothing on the object could prevent that.

## Decision

The annotation `opmodel.dev/unmanaged-fields` names fields of its object, one in each line. `fieldowner.KeepUnmanaged` returns what a frontend applies so that these fields keep the value of the cluster. The library reads the annotation for both frontends, so that an app behaves the same when it changes hands.

A field is written as the API server writes it in a conflict, such as `.spec.template.spec.containers[name="shop"].image`. A JSON pointer was rejected, because its position names the wrong container when another one is put in front. A form of our own was rejected, because a line can be copied from a message of `kubectl` as it is.

A field that another program holds is left out of the apply, and every other field is sent with the live value. Sending each with the live value was rejected: the other program then gets a conflict at its next server-side apply. The managers of `kubectl` do not count as another program, because a frontend that undoes hand edits takes over their fields first, and a field that was left out would go away with that.

Where the library would have to guess what a line means, it returns the line and changes nothing. Where it does not know who holds a field, it sends the live value, which keeps it for sure.

Security: whoever may change an object can already change each of its fields, so the annotation gives no new right. The verdict names fields and never a value, because a value can be a password.

## Consequences

**Positive:** One line on an object settles who decides a field, for a person, a policy and a module author alike.

**Negative:** A new version of a module does not reach such a field. The verdict names each one that differs, and a frontend has to show that.

**Trade-off:** When Kubernetes requires a field that the live object lacks, the apply is refused until the line is taken away. The library knows no schema, so it cannot tell. The same happens when a named field and a rendered one exclude each other, such as the value and the source of a variable. Without a refusal such a variable can also end up empty after an undo. Naming the whole variable repairs both. When another program held a named field and lets go of it, the value goes too, and OPM does not bring back the one of the module until the line is gone.

**Operational:** A frontend calls `KeepUnmanaged` before the other verdicts of the package and gives them its result as the rendered object. It sets the resource version that it read on what it applies, so that a change in between is not put back. When it makes an object anew, it applies the render itself.
