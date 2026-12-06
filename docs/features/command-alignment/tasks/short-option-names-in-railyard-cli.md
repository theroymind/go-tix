---
type: task
status: todo
feature: command-alignment
scope: medium
review: pending
depends_on: []
summary: railyard-cli's options get one-letter short names, released as a new tag.
created_at: 2026-12-06T19:55:28Z
updated_at: 2026-12-06T19:56:23Z
---

# Short option names in railyard-cli

## Description

cli.Option in railyard-cli gets a one-letter short name, so -t VALUE parses as --type VALUE. The work is in the theroymind/railyard-cli repo, which has no local checkout yet, and ends with a new minor tag. Short names don't bundle, so -tj is an unknown option, which keeps the parser simple. It gets a review because it changes a public type that other apps import.

## Files

- railyard-cli/arguments.go
- railyard-cli/arguments_test.go

## Acceptance criteria

- [ ] An Option with Short set to t parses -t task as the long option with the value task.
- [ ] A boolean Option with Short set to j parses -j as enabled.
- [ ] A bundled short option such as -tj fails as an unknown option.
- [ ] A Specification with two options that share a short name fails with an error.
- [ ] The usage error for an unknown short option names the option.
- [ ] railyard-cli has a new minor tag that holds the change.
