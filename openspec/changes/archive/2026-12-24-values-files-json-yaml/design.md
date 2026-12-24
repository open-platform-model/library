## Context

`compileSource` loads every file-backed source through `cue/load`. A JSON, YAML or text file becomes an orphaned file of the instance, so the built value is empty and nothing fails.

## Decisions

- The extension of a file-backed origin selects the format. An origin that names no file stays CUE source, because a caller can label bytes with any name.
- JSON and YAML go through `cuelang.org/go/encoding/json` and `encoding/yaml`. Their syntax trees give positions in the user's file.
- The YAML decoder reads several documents as one list with no opening token. That is how a stream is told apart from a list.
- A CUE file is not refused for a field beside `values`, because a helper field there is legitimate. The kernel reports the fields that nothing in the file refers to, and the frontend warns.
- `Source` keeps its two fields. `SourceJSON` returns bytes and no `cue.Value`, so the kernel still has no raw-load method.

## Alternatives

- Refuse JSON and YAML: rejected, the formats are wanted.
- Let a frontend decode its own files for a merge: rejected, the two readings would drift apart.
