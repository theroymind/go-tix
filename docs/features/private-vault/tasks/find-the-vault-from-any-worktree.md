---
type: task
status: done
feature: private-vault
scope: medium
review: pending
depends_on: []
summary: With no .tix/ above the current folder, tix uses the .tix/ of the repo's first worktree.
created_at: 2026-12-08T17:50:18Z
updated_at: 2026-12-08T17:55:57Z
---

# Find the vault from any worktree

## Description

Extend the `.tix/` lookup in `backend.FindDirectory`. The walk up from the current folder runs first and wins. When it finds nothing, tix asks git for the common git folder and uses the `.tix/` beside it. Call `git rev-parse --git-common-dir` through the child process helper of `railyard-cli`, so the change adds no dependency. Review is due: lookup order has edge cases.

## Files

- internal/tix/backend/directory.go
- internal/tix/backend/directory_test.go
- docs/tix/SPEC.md

## Acceptance criteria

- [x] In a linked worktree with no `.tix/`, `tix ls` lists the tickets of the first worktree.
- [x] In that worktree, `tix add` writes the note into the vault of the first worktree.
- [x] In that worktree, `tix path REF` prints a path under the first worktree.
- [x] A `.tix/` found by the walk up wins over the `.tix/` of the first worktree.
- [x] With no `.tix/` and no git repo, tix reports `not in a tix repo`, as before.
- [x] The spec states the lookup order.
