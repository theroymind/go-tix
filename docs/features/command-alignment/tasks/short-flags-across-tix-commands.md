---
type: task
status: done
feature: command-alignment
scope: small
review: none
depends_on: [one-doc-command-with-list-aliases, vault-status-names-in-status, short-option-names-in-railyard-cli]
summary: Every tix command takes -t, -s, -p, -j, -a and -d for the same options.
created_at: 2026-12-06T19:55:28Z
updated_at: 2026-12-06T20:16:11Z
---

# Short flags across tix commands

## Description

go-tix moves to the railyard-cli tag with short names, and every command gives the same short name to the same option. The set is -t type, -s status, -p parent, -j json, -a all and -d description. No other option gets a short name, so each letter keeps one meaning. It gets no review because it only adds a field to each option list.

## Files

- go.mod
- internal/tix/settings.go
- internal/tix/ls.go
- internal/tix/docs.go
- internal/tix/add.go
- internal/tix/ready.go
- internal/tix/tix.go
- docs/tix/SPEC.md

## Acceptance criteria

- [x] go.mod requires the railyard-cli tag that adds short names.
- [x] tix list -t idea lists the vault's ideas.
- [x] tix ls -s open -p REF prints the same rows as the long form.
- [x] tix doc add -t idea -d TEXT TITLE creates the doc with TEXT as its description.
- [x] A test fails when one option name has two different short names across commands.
- [x] The help and SPEC.md list the six short names once.
