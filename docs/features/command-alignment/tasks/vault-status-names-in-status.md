---
type: task
status: todo
feature: command-alignment
scope: medium
review: pending
depends_on: [ls-lists-docs-by-doc-type]
summary: --status takes the vault's own status names, and docs ls checks its status.
created_at: 2026-12-06T19:55:28Z
updated_at: 2026-12-06T19:56:23Z
---

# Vault status names in --status

## Description

The --status option of ls takes the status names the vault's ticket types map, such as todo, as well as the canonical names. docs ls --status rejects a status that no listed doc type has, in place of an empty table. A vault name that two types map to different canonical statuses is a usage error that names both. It gets a review because the status mapping has edge cases across types.

## Files

- internal/tix/ls.go
- internal/tix/docs.go
- internal/tix/status.go
- internal/tix/ls_test.go
- internal/tix/docs_test.go
- docs/tix/SPEC.md

## Acceptance criteria

- [ ] tix ls --status todo prints the same rows as tix ls --status open in this repo.
- [ ] tix ls --status bogus names the canonical and the vault status names in its error.
- [ ] tix docs ls --status bogus fails with exit code 2 and names the doc statuses.
- [ ] A vault name that maps to two canonical statuses fails with exit code 2 and names both.
- [ ] The ls and docs ls rows in SPEC.md describe the status names each takes.
