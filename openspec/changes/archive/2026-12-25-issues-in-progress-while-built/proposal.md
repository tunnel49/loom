## Why

The main view of the Weave board, the organization's GitHub Project, is to show which issues are being worked on. It
doesn't: on 2026-12-25 all 289 open issues had the status Backlog, also the 16 that an open pull request is linked to.
GitHub documents that it moves an issue to In progress or In review when a pull request is linked to it. It does that for
none of ours, and we don't know why. The project's own workflow for linked pull requests is on, but it only copies the
issue's status, which is still Backlog.

If GitHub's own moves start to work, they put an issue In review once its pull request is ready. On our board In review is
for pull requests only, and the main view hides that column, so such an issue would disappear from it.

Task: [loom#721](https://github.com/tunnel49/loom/issues/721).

## What Changes

In each run for pull requests, `cmd/intake` also goes through the open issues on the project. One that an open pull request
closes gets the Status In progress. One that is In progress or In review without such a pull request gets Backlog.

## Limits to hold to

- An issue is never In review. That Status says that a pull request waits for a person.
- In progress on an issue means that an open pull request closes it, and nothing else. So one that a person set by hand
  without such a pull request goes back to Backlog.
- Todo stays as it is while no pull request closes the issue, and so does an issue without a Status: `scripts/intake.sh`
  gives that one Backlog.
- Closed issues and issues archived on the project are left alone. A merged pull request closes its issue, and the
  project's own workflow then sets Done.
- Whether a pull request closes an issue is GitHub's answer, never worked out from the text of the pull request.
- The log names issues by repository and number, never by title.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `project-intake`: adds the requirements "An issue is In progress while a pull request closes it" and "An issue without an
  open pull request isn't In progress". Modifies "Open issues on the project have a Status", which said that intake never
  changes a Status that is set, and "A refusal doesn't stop the rest", which now covers issues and Backlog too.

## Impact

- `internal/intake` and the stand-in for GitHub in its tests, `apps/intake.json`, `docs/design.md` and `docs/setup.md`. No
  new dependency.
- **A new permission, set by a person before the pull request that builds this is merged:** the App
  `tunnel49-loom-intake` gets Issues: write instead of read. The project keeps an issue's own status the same as its Status
  there, and GitHub documents that it moves an item back when whoever moved it can't set the issue's status. With write
  access the App could also close, reopen and edit issues in all our repositories. Its key stays open to `main` only.
- Decision record 0013 is amended in the pull request of this proposal. The comment at the top of
  `.github/workflows/intake.yaml` is corrected by hand with the permission.
- A run starts when the title check of a loom pull request finishes, and in the sweep, which GitHub starts a few times a
  day. So an issue whose pull request was closed without a merge goes back to Backlog at the next of those.

GitHub's API, as the command needs it beside what it calls today:

- The open issues on the project, 100 at a time, with `pageInfo { hasNextPage endCursor }` and `after`:
  `projectV2(number: $n) { items(first: 100, after: $after, query: "is:issue is:open") { nodes { ... } } }`. Archived items
  are left out unless asked for.
- Of each item: `id`, `fieldValueByName(name: "Status")` as for a pull request, and `content { ... on Issue { number state
  repository { name } closedByPullRequestsReferences(first: 1) { totalCount } } }`. The last counts only open pull requests,
  unless `includeClosedPrs` is set. `state` is `OPEN` or `CLOSED`.
- Setting it: the mutation that sets a pull request's Status.
