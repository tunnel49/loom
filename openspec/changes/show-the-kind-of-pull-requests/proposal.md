## Why

The Weave board, the organization's GitHub Project, shows which pull requests wait for a person, but not what each one
asks of them. Approving a proposed change, a decision record or finished code are different questions, and only the
title hints at which it is. On 2026-12-24, 36 pull requests were open: 18 with code, 14 with a proposed change and 4
with a decision record.

Task: [loom#623](https://github.com/tunnel49/loom/issues/623), part of
[loom#622](https://github.com/tunnel49/loom/issues/622).

## What Changes

`cmd/intake` also sets the project's field `PR kind` on each open pull request it puts there, from the files the pull
request changes. Which kinds there are, and which files make them, is a list in `config/planning.json`:

| Kind | Files it is about | Except |
|---|---|---|
| Decision | `/docs/decisions/` | |
| Code | `/openspec/changes/archive/` | |
| Design | `/openspec/changes/`, `/openspec/specs/` | `/openspec/changes/*/tasks.md` |
| Code | `*` | `*.md`, `/openspec/` |
| Other | | |

A pull request gets the first kind that one of its files fits, so a change that moves to the archive is Code.

## Limits to hold to

- The kind is information for people. Nothing reads it to decide what may merge.
- The field and its options are made by Tackler, not by intake. Intake only sets a value.
- OpenSpec and decision records are how we work today, and another repository or workflow need not use them. So the
  code knows no path and no kind: both come from the list. The list is no part of the sandbox, a build or a merge.
- A moved file counts by its new name. A deleted one counts by the name it had.
- `definition.Matches` in `internal/definition` already matches patterns in this form.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `project-intake`: adds the requirements "A pull request's kind is on the project", "The kinds are configuration", "Our
  kinds are Decision, Design, Code and Other" and "A missing kind doesn't stop the rest".

## Impact

- `internal/intake`, `config/planning.json`, and the stand-in for GitHub in its tests. No new permission, workflow or
  dependency.
- The pull request that builds this is merged only once the field is on the project
  ([tackler#397](https://github.com/tunnel49/tackler/issues/397)), or every run of intake fails until then.
- Decision record 0013 gets a line about the field in the pull request of this proposal.

GitHub's API, as the command needs it beside what it calls today:

- The files of a pull request: `GET /repos/<org>/<repo>/pulls/<number>/files?per_page=100&page=<n>`, each with
  `filename`, which is the new name of a moved file. A page with fewer than 100 is the last.
- The field with its options, in the query that reads the project:
  `kind: field(name: "PR kind") { ... on ProjectV2SingleSelectField { id options { id name } } }`. It is null when the
  project has no such field.
- The value an item has, in the mutation that adds it:
  `kind: fieldValueByName(name: "PR kind") { ... on ProjectV2ItemFieldSingleSelectValue { name } }`
- Setting it: the mutation that sets the Status, with the other field's id.
