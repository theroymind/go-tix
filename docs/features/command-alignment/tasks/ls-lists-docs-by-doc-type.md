---
type: task
status: done
feature: command-alignment
scope: medium
review: pending
depends_on: []
summary: tix ls --type takes a doc type and lists those docs.
created_at: 2026-12-06T19:55:11Z
updated_at: 2026-12-06T20:01:54Z
---

# ls lists docs by doc type

## Description

tix ls --type T lists docs when T is a doc type, and tickets when T is a ticket type. It reuses the doc store and the doc table that docs ls prints, so both commands print the same rows. Plain ls with no --type stays tickets only, because sketch and the kit read its output. It gets a review because it joins the ticket and doc paths in one command.

## Files

- internal/tix/ls.go
- internal/tix/docs.go
- internal/tix/typename.go
- internal/tix/ls_test.go
- internal/tix/tix.go
- docs/tix/SPEC.md

## Acceptance criteria

- [x] tix ls --type idea prints the same rows as tix docs ls --type idea.
- [x] tix ls --type idea --json prints the same JSON as tix docs ls --type idea --json.
- [x] tix ls with no --type lists no docs.
- [x] tix ls --type nope fails with exit code 2 and names every ticket type and doc type.
- [x] The type error uses the vault's own names, such as feature and idea, not epic.
- [x] The ls row in SPEC.md and the ls help line say that a doc type lists docs.
