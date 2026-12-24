## Context

The kernel returns CUE errors and typed causes. The path, the arguments and the positions of each CUE error are readable; the fields a schema has and the fields it marks as secret are known only where the kernel makes the error.

## Decisions

- One function over the error chain, so every error of every verb is covered and no verb changes its signature.
- A value is quoted only when the schema of its field is known and shows no secret. The kernel records that in a wrap that adds no text, so an error without it shows types. A wrap was chosen over a change of the CUE errors, which stay as CUE made them.
- A disjunction is one finding. When the value fails a constraint of one branch, the other branches are defaults and are left out.
- At most 20 findings, and a quoted value of at most 60 characters.
- The root of a registry module in memory spells `/` as `~`, which no module path holds.

## Alternatives

- Change the texts of the errors: rejected, consumers match them and the text of a CUE list holds one entry only.
- A formatter in the library: rejected, layout belongs to the frontend.
