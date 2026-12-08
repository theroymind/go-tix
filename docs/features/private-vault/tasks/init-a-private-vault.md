---
type: task
status: done
feature: private-vault
scope: small
review: none
depends_on: []
summary: tix init --private lists .tix/ and the vault folder in the repo's info/exclude.
created_at: 2026-12-08T17:50:18Z
updated_at: 2026-12-08T17:58:37Z
---

# Init a private vault

## Description

Add option `--private` to `tix init`. It appends `.tix/` and the vault root to the `info/exclude` file of the common git folder. That file is local to the clone, so the team's `.gitignore` does not change. No review: one option in one command.

## Files

- internal/tix/init.go
- internal/tix/init_test.go
- internal/tix/help.go
- docs/tix/SPEC.md

## Acceptance criteria

- [x] `tix init --private` adds the line `/.tix/` to the repo's `info/exclude` file.
- [x] `tix init --private --docs docs-local` adds the line `/docs-local/` to the same file.
- [x] A line that the file already holds is not added again.
- [x] Outside a git repo, `tix init --private` fails with a message before it writes a file.
- [x] `tix init` without `--private` leaves `info/exclude` unchanged.
- [x] `tix help init` and the spec list `--private`.
