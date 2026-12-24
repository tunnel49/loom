## Why

The Weave board, the organization's GitHub Project, shows which pull requests wait for a person, but not what each one
asks of them. Approving a proposed change, a decision record or finished code are different questions, and only the
title hints at which it is. On 2026-12-24, 36 pull requests were open: 18 with code, 14 with a proposed change and 4
with a decision record.

Task: [loom#623](https://github.com/tunnel49/loom/issues/623), part of
[loom#622](https://github.com/tunnel49/loom/issues/622).

## What Changes

`cmd/intake` also sets the project's field `PR kind` on each open pull request it puts there, from the files the pull
request changes:

| Kind | What a person looks at |
|---|---|
| Decision | A decision record |
| Design | A proposed OpenSpec change: what should be built |
| Code | Something built or changed, or a finished change moved to the archive |
| Other | The rest, such as documentation |

One that fits several gets the first of them in this order.

## Limits to hold to

- The kind is information for people. Nothing reads it to decide what may merge.
- The field and its options are made by Tackler, not by intake. Intake only sets a value.
- The agent's own ticks in a change's `tasks.md` don't make its pull request a design.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `project-intake`: adds the requirements "A pull request's kind is on the project", "What a person has to decide is a
  decision or a design", "What is built is code" and "A missing kind doesn't stop the rest".

## Impact

- `internal/intake`, and the stand-in for GitHub in its tests. No new permission, workflow or dependency.
- The pull request that builds this is merged only once the field is on the project
  ([tackler#397](https://github.com/tunnel49/tackler/issues/397)), or every run of intake fails until then.
- Decision record 0013 gets a line about the field in the pull request of this proposal.

GitHub's API, as the command needs it beside what it calls today:

- The files of a pull request: `GET /repos/<org>/<repo>/pulls/<number>/files?per_page=100&page=<n>`, each with
  `filename`, `status` (`added`, `modified`, `removed`, `renamed` and a few more) and, when renamed,
  `previous_filename`. A page with fewer than 100 is the last.
- The field with its options, in the query that reads the project:
  `kind: field(name: "PR kind") { ... on ProjectV2SingleSelectField { id options { id name } } }`. It is null when the
  project has no such field.
- The value an item has, in the mutation that adds it:
  `kind: fieldValueByName(name: "PR kind") { ... on ProjectV2ItemFieldSingleSelectValue { name } }`
- Setting it: the mutation that sets the Status, with the other field's id.
