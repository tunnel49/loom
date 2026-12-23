## Why

A pull request that the factory opens gives no reason. Its Why only says which issue asks for it, so whoever reviews it,
or reads the commit on `main` later, has to open the issue. The change that was built has the reason, in the Why of its
proposal.

Task: [loom#543](https://github.com/tunnel49/loom/issues/543), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- When a step builds the OpenSpec change that its issue names, the Why of its pull request is the Why of that change's
  proposal, followed by the link to the issue.
- When the issue names no change, and for the step `propose`, the Why stays as it is.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-result`: modifies "The pull request follows the conventions", and adds "The pull request gives the change's
  reason".

## Impact

- `internal/finalize`, and `internal/prepare` and `internal/act` as far as they hand on what finalize needs.
- The proposal is `openspec/changes/<change>/proposal.md` in the commit the step worked on, which finalize has checked
  out in `COMMIT_DIR`. Its reason is what stands under `## Why`, up to the next heading.
- The paragraph that starts with `Task:` or `Tasks:` is a link to the issue and what it is part of. The pull request has
  its own link, so that paragraph is left out.
- The lines of a proposal are broken at about 115 characters. GitHub shows each line break in a pull request's
  description, so the lines of a paragraph, or of an item in a list, are joined.
- The reason never comes from the issue's text, which can be edited after the change was approved.
- A person approved the proposal on `main`, so its text needs no check before it is used.
- Finalize gets the issue's number and title, and not which change it names. Its App has no permission for issues. The
  workflow files stay as they are, and they already pass files on: act gets every file that prepare puts in its
  `UPLOAD_DIR`, and finalize every file that act puts in its own. The agent's report goes to the pull request that way.
- `docs/sandbox.md`.
