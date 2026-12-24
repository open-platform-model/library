## Context

CUE names an identifier it cannot resolve. A forgotten quote makes a password an identifier.

## Decisions

- For an entry about something typed, only the formats that the library words itself or that name a file or package are kept; every other one becomes "this is not a value; put text in quotes".
- A field name below a secret is not shown.
- Constants are shown only while a module or catalog is built, which has no value of a user but `debugValues`. In an instance build a value of the user can reach a module's field, so types stay there.

## Alternatives

- Show constants whenever every position is in a module: rejected, a value put into a text by the module has only such positions.
