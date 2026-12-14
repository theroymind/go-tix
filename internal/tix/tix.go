// Package tix provides the tix commands, which create, list, show, change and complete the tickets in a .tix
// directory, and list, show and change the docs a backend holds beside them.
package tix

import "github.com/theroymind/railyard-cli"

const usage = `usage: tix <command> [arguments]

commands:
  init [--prefix PREFIX] [--backend vault|yaml] [--docs DIR] [--private]
                         (a starter vault by default; without --prefix, asks for each setting;
                         --private lists .tix/ and the docs directory in the repo's info/exclude)
  add --type TYPE [--parent REF] [--priority N] [--tag T]... [--dependency REF]... [--acceptance A]... [--description D] [--file PATH]... [--set KEY=VALUE]... [--external-id ID] [--external-url URL] [--draft] TITLE
                         (prints the new id; --file lists a path under the files section, --set writes as set does)
  show REF [--with-parent] [--json]
                         (the ticket's own text with its criteria numbered, or a doc when no ticket matches;
                         --with-parent follows it with its parent's)
  path REF               (the absolute path of the file holding the ticket or doc)
  ls [--status S] [--type T] [--tag T] [--parent REF] [--all] [--json]
                         (a table of ID, TYPE, STATUS, PRIORITY when any ticket has one, each of the vault's
                         list_properties, then TITLE; each child indented under its parent;
                         a doc type T lists those docs as doc ls does; S is a ticket status or a vault's
                         note status, such as todo)
  ready [--type T] [--parent REF] [--json]
                         (open tickets with every dependency done, as ls prints them; --parent keeps one feature's)
  start REF...           (status in_progress: being built)
  review REF...          (status in_review: built, being reviewed)
  done [--force] REF...  (refuses, changing none, while a criterion other than a hand check is unticked; prints
                         the hand checks it leaves open)
  set REF KEY=VALUE...   (raw write to a ticket or doc; takes the values the file holds, not the ones ls shows;
                         description=D replaces the text under the description heading or the title)
  unset REF KEY...       (removes each key; refuses a required one, and a ticket's description, its body)
  body REF [--file PATH] (replaces the ticket's or doc's text after its frontmatter with PATH's, or stdin's)
  dep REF DEPENDENCY_REF...
                         (refuses one that would form a cycle, naming its path)
  undep REF DEPENDENCY_REF...
  tick REF (N... | --all)
                         (N is a criterion number from show or ac ls)
  untick REF (N... | --all)
  ac ls [--open] REF     (the numbered criteria, or only the unticked ones; acceptance-criteria is ac's long name)
  ac set REF N TEXT
  ac add REF TEXT        (a TEXT starting "Hand check: " makes a criterion only a human checks)
  ac rm [--force] REF N...
                         (deletes each criterion N, numbered as before the call; refuses to delete the last one
                         without --force)
  ac hand                (every unticked hand check, done tickets' too, as ID N TEXT for tick)
  doc ls [--type T] [--status S] [--json]
                         (S must be a status the listed doc types list)
  doc show REF [--json]
  doc add --type T [--set KEY=VALUE]... [--description D] TITLE
                         (prints the new id; --set writes as set does, and D replaces the template's text under
                         the description heading or the title, in the same write)
  backlinks REF [--json]
  context REF [--depth N] [--json]
                         (a card for each note within N hops, default 2, over parents, dependencies, wikilinks
                         and backlinks)
  supersede OLD NEW      (marks the OLD doc superseded by NEW)
  lint (REF... | --all)  (checks each note's required sections, their template text, summary, status and links;
                         prints PATH: RULE: MESSAGE for each problem and exits 1 when there is any)
  gate (REF... | --staged)
                         (lint on the staged ticket and doc notes, or the REFs; for a pre-commit hook)
  help [COMMAND]         (or -h or --help, after a command for its usage alone)

A set VALUE written as a list, such as [a, b], replaces the value with that list, and [] empties it; a wikilink
such as [[slug]] stays text. A ref is an id or a unique prefix of one. A TYPE is epic, feature or task, or the project's own name for one, such
as phase. docs is an alias of doc, and list of ls wherever ls is a command or subcommand. The table output is
the one to read; --json is for a program.

In every command, -t, -s, -p, -j, -a and -d are short for --type, --status, --parent, --json, --all and
--description; short options don't combine, so -aj is an error.
`

var Program = cli.Program{
	Name:  "tix",
	Usage: usage,
	Commands: map[string]cli.Command{
		"init":                    runInit,
		"add":                     runAdd,
		"show":                    runShow,
		"path":                    runPath,
		commandLs:                 runLs,
		commandList:               runLs,
		"ready":                   runReady,
		"start":                   runStart,
		"review":                  runReview,
		"done":                    runDone,
		"set":                     runSet,
		"unset":                   runUnset,
		"body":                    runBody,
		"dep":                     runDep,
		"undep":                   runUndep,
		"tick":                    runTick,
		"untick":                  runUntick,
		"ac":                      runAc,
		commandAcceptanceCriteria: runAc,
		commandDoc:                runDoc,
		commandDocs:               runDoc,
		"backlinks":               runBacklinks,
		"context":                 runContext,
		"supersede":               runSupersede,
		"lint":                    runLint,
		"gate":                    runGate,
	},
}
