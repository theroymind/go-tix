---
type: task
status: todo
feature: command-alignment
scope: small
review: none
depends_on: [short-flags-across-tix-commands]
summary: The kit's tix reference uses the canonical command spellings.
created_at: 2026-12-06T19:55:28Z
updated_at: 2026-12-06T19:56:23Z
---

# Kit tix reference uses canonical names

## Description

The kit plugin's tix reference names tix's commands for the kit's tracker verbs. It moves to the canonical spellings: doc, ls --type for docs, and the long flags. It keeps the long flags, because an agent reads them more reliably than short ones. It gets no review because it only changes one reference file.

## Files

- /Users/ericroy/Development/claude-skills/plugins/kit/references/tix.md

## Acceptance criteria

- [ ] The list notes row uses tix ls --all for tickets and tix doc ls for docs.
- [ ] No row in the reference uses docs as a command name.
- [ ] Every command in the reference runs without a usage error in this repo.
