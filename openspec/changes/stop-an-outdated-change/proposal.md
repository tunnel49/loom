## Why

An OpenSpec change holds the whole new text of each requirement it modifies. When somebody edits that requirement on
`main` after the change was written, building the change works from the older text, and archiving it takes the edit away.
OpenSpec doesn't notice, as long as no scenario goes missing. It happened with the change `report-on-the-pull-request`,
whose archiving would have dropped the words "a step whose result is a patch". They were kept because a person saw it
([loom PR 541](https://github.com/tunnel49/loom/pull/541)).

Task: [loom#582](https://github.com/tunnel49/loom/issues/582), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- The step `implement` stops before its agent starts when a requirement that its change modifies, removes or renames has
  another text in the step's commit than when the change was last edited.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `implement-step`: adds "An outdated change isn't built".

## Impact

- `internal/prepare` and `docs/sandbox.md`.
- The checkout that prepare gets has no history. GitHub's API gives it, with the token that the prepare job has for
  reading the repository: `GET /repos/{owner}/{repo}/commits?path=openspec/changes/<change>&sha=<commit>&per_page=1` gives the
  commit that last edited the change, and `GET /repos/{owner}/{repo}/contents/openspec/specs/<spec>/spec.md?ref=<that commit>`
  the spec as it was then.
- Any edit in the change's folder counts. So a change whose text still holds is built again once somebody has compared
  the two and said so in its proposal.
- A change that was written as an earlier one would leave the text stops too, once that earlier one is archived. Nothing
  tells it from an edit that the change doesn't know of.
- A pull request that is open while `main` moves isn't covered here. GitHub shows a conflict then, once pull requests of the
  factory also archive.
- Only `implement` builds from a change on `main`. A review or a fix works on a commit that was built already.
