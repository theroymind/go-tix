---
type: feature
status: in-progress
summary: One consistent set of tix command names, aliases, short flags and status names.
created_at: 2026-12-06T19:54:43Z
updated_at: 2026-12-06T19:58:41Z
---

# Command alignment

## Description

tix grew its commands one at a time, and it shows: docs list with `docs ls` but show and add with `doc`, `list` only works at the top level, no flag has a short form, and `ls --type idea` fails with an error nobody can read. Anyone typing from memory, human or agent, trips on it. This makes the commands guessable: one way to list anything, both spellings of a noun work, and the same short flags everywhere.

`tix ls --type T` lists docs when T is a doc type, through the doc store `docs ls` already uses, and tickets otherwise; plain `ls` stays tickets only, so `sketch` and the kit see the same output as today. `doc` becomes the name help shows, with `docs` kept as an alias, and both take `ls`, `list`, `show` and `add`; `list` aliases `ls` everywhere, `ac list` included. `--status` takes the vault's own status names, such as `todo`, the way `--type` already takes `feature`, and `docs ls --status` rejects a status its type doesn't list. Short flags (`-t`, `-s`, `-p`, `-j`, `-a`, `-d`) need a short name on `cli.Option` in `railyard-cli`, so that lands there first as a new release, then go-tix moves to it.

No command is removed, so every existing script, `sketch`'s `tix ls` and `tix show`, and the kit's commands keep working. Each task updates the help in `internal/tix/tix.go` and the CLI table in `docs/tix/SPEC.md` for its own change. Out of scope: renaming any command, and listing docs in plain `ls`.

## Acceptance criteria

- [ ] `tix list -t idea` lists the vault's ideas.
- [ ] `tix doc ls`, `tix docs ls`, `tix doc list` and `tix docs show REF` all work.
- [ ] `tix ac list REF` prints the same lines as `tix ac ls REF`.
- [ ] `tix ls --status todo` lists the open tickets.
- [ ] `tix ls --type nope` names every ticket and doc type the vault has.
- [ ] The kit's `references/tix.md` uses the canonical spellings.
- [ ] Hand check: Typing commands from memory in this repo, you hit no spelling that tix refuses.
