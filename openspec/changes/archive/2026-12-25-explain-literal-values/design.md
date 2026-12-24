## Context

A looked-up value is evaluated, so a reference reads like the text it points to.

## Decisions

- The syntax node of a field tells a literal from an expression. A file the kernel renders from the values holds results, so it gives no literal.
- Only an unresolved reference is told to quote its text.

## Alternatives

- Track every reference to a secret: rejected, an interpolation and a `let` hide it.
