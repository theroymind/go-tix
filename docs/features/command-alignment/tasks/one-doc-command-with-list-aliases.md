---
type: task
status: done
feature: command-alignment
scope: small
review: none
depends_on: [ls-lists-docs-by-doc-type]
summary: doc and docs are one command, and list aliases ls everywhere.
created_at: 2026-12-06T19:55:11Z
updated_at: 2026-12-06T20:11:50Z
---

# One doc command with list aliases

## Description

doc and docs become one command, and each takes ls, list, show and add. list becomes an alias of ls in every place ls is a subcommand, ac included. Help shows only doc and ls, and says once that docs and list are aliases. It gets no review because it only adds names to existing dispatch.

## Files

- internal/tix/docs.go
- internal/tix/criterion.go
- internal/tix/tix.go
- internal/tix/help.go
- internal/tix/docs_test.go
- internal/tix/help_test.go
- docs/tix/SPEC.md

## Acceptance criteria

- [x] tix doc ls and tix docs ls print the same rows.
- [x] tix docs show REF prints the same text as tix doc show REF.
- [x] tix docs add --type idea TITLE creates a doc and prints its id.
- [x] tix doc list and tix ac list REF print the same lines as their ls form.
- [x] tix help docs prints the usage lines of doc.
- [x] The full help shows doc, not docs, and names docs and list as aliases once.
