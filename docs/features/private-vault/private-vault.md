---
type: feature
status: in-progress
summary: A vault that git ignores and every worktree of the repo reaches, for repos whose team must not see the notes.
created_at: 2026-12-08T17:50:18Z
updated_at: 2026-12-08T17:58:55Z
---

# Private vault

## Description

At work the notes are yours alone, so the vault can't be committed. Today that means a hand-made `docs-local` and a symlink in every ticket worktree. With this, `tix init --private` writes the vault as usual and lists `.tix/` and the vault folder in the repo's `info/exclude`, so nothing shows in `git status` and the team's `.gitignore` stays untouched.

Git-ignored files don't follow a checkout, so tix also learns where to look. It still walks up from the current folder first. When that finds no `.tix/` and the folder is inside a git worktree, it uses the `.tix/` of the repo's first worktree, which it finds by asking git for the common git folder. One vault then serves the root clone and every ticket worktree, and the symlinks go away. Out of scope: a vault outside the repo, and any sync with an outside tracker.

## Acceptance criteria

- [ ] Hand check: At work, `git status` shows neither `.tix/` nor `docs-local/` after `tix init --private --docs docs-local`.
- [ ] Hand check: At work, `tix ls` in a ticket worktree lists the root clone's notes with no symlink.
