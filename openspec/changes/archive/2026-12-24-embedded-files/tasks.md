# Tasks

## 1. The overlay carries the embedded files

- [x] 1.1 `opm/internal/sourcetree`: add overlay tests that cover a named file, an unnamed file, a glob, a package in a subdirectory and a missing file
- [x] 1.2 `opm/internal/loader`, `opm/kernel`: add tests that cover "Staged overlay carries the files an embed names", "A module embedding a non-CUE file acquires from a directory", "A module that embeds a file renders" and "A missing embedded file is a build error"
- [x] 1.3 `opm/internal/sourcetree`: add the files that embed attributes name to the overlay
- [x] 1.4 Update the comments in `opm/internal/sourcetree`, `opm/internal/loader` and `opm/kernel` that state the old limit, and add the section to `docs/getting-started.md`
- [x] 1.5 Run `task check` and `go test ./...`
