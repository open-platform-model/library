# Design

One pure function, `disks.Moves`, over unstructured objects, so that both frontends refuse alike and the tier stays free of a cluster client. `disks.ClaimNames` tells a frontend which claims to read by name, so that a claim without labels is not mistaken for an absent one. `disks.Message` words the refusal.

A claim that cannot be read is passed apart from the claims, so that "forbidden" never reads as "absent". With one, only the live StatefulSet can show the change.

The rule compares the claim of the first copy only, and treats a renamed volume, component or instance as new.
