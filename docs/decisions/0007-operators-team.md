# 0007 — Operators are a team, not a username

Date: 2026-12-09 · Status: proposed

## Context
Authority in Loom is one person: the org variable `LOOM_OPERATOR` holds a GitHub login, every
agent checks `github.actor == vars.LOOM_OPERATOR`, warp puts that user (`actor_type: User`) on
the `loom-main` ruleset's bypass list, and the `warp` environment names that user as required
reviewer. The owner wants authority to come from a group or role instead. It will still have
one member, but config should name a role, not a person, and a second operator should be a
membership change, not an edit across workflows.

Constraints found while designing this:

- **`GITHUB_TOKEN` can't read team membership.** `GET /orgs/{org}/teams/{team}/memberships/{user}`
  needs the org permission *Members: read*, which `GITHUB_TOKEN` never has. The Claude GitHub
  App is Anthropic's; we can't add permissions to it.
- **Job `if:` can't call an API.** Today the operator check is a free expression: a stranger's
  comment or label starts no runner. Any check that calls an API needs a gate job first.
- **`author_association`** (OWNER/MEMBER/COLLABORATOR) knows nothing about teams, and label
  events (shuttle's trigger) don't carry it for the labeller.
- **Native GitHub places do understand teams:** ruleset bypass actors (`actor_type: Team`,
  `actor_id` = team id; also `RepositoryRole`, `OrganizationAdmin`) and environment required
  reviewers both accept a team.

Options for the workflow check:

| Option | Check in workflows | Cost |
|---|---|---|
| A. Team + mirrored list | `if:` against org variable `LOOM_OPERATORS` (comma-separated logins), which mirrors the team; warp refuses to run when they differ | the list is a copy that must be kept in step (one entry today) |
| B. Live team lookup | gate job mints a token from a new App with org Members: read, calls the membership API | an App key exposed to every agent run in every repo; an extra job (and runner) on every event, including strangers' comments |
| C. Repo role | gate job asks `GET /repos/{r}/collaborators/{actor}/permission` (works with `GITHUB_TOKEN`) and requires `admin`/`maintain` | extra job on every event; org owners always count; needle's comment filter still needs a list |

## Decision
Option A.

1. **Source of truth: the team `loom-operators`** in `tunnel49` (visible, owner as its only
   member). Who is an operator is decided there, nowhere else.
2. **Native checks use the team directly:**
   - warp sets the ruleset bypass to `{ actor_type: "Team", actor_id: <team id>, bypass_mode: "pull_request" }`
     and gives the team **Maintain** on the repo (bypass is only useful with merge rights).
   - The `warp` environment's required reviewer is the team (and so is every future flow's).
3. **Workflows check a mirror of the team:** org variable `LOOM_OPERATORS`, comma-separated
   logins, no spaces. Every `github.actor == vars.LOOM_OPERATOR` becomes
   `contains(format(',{0},', vars.LOOM_OPERATORS), format(',{0},', github.actor))`
   (commas on both sides so `bob` never matches `bobby`; `contains` is case-insensitive like
   logins). The checks stay free expressions in `if:`, and needle's `include_comments_by_actor`
   takes the variable as is.
4. **warp keeps the mirror honest:** it reads the team's members and stops with an error naming
   the difference if `LOOM_OPERATORS` doesn't match. warp runs for every new repo, so drift
   can't go unnoticed for long. For this the `tunnel49-loom-warp` App gets one organization
   permission, **Members: read** (read-only; it also lets warp look up the team id and grant the
   team access). This is a narrow exception to ADR 0006 point 4.
5. **darner's and batten's exceptions keep their shape;** only "the operator" becomes "an
   operator":
   - darner: the reed run was started by an operator or claude[bot], and the issue is
     `weft:weaving` (set only by shuttle after an operator's label). Unchanged otherwise.
   - batten: the approving reviewer and the actor must be operators. With several operators the
     rule becomes: for the head commit, at least one operator's latest review is an approval of
     that commit, and no operator's latest review requests changes. With one operator this is
     exactly today's rule.
6. **Migration without a flag day:** workflows read `vars.LOOM_OPERATORS || vars.LOOM_OPERATOR`
   until every repo is re-warped, then `LOOM_OPERATOR` and the fallback are deleted.
   The team slug lives in org variable `LOOM_OPERATOR_TEAM` (default `loom-operators`), so no
   personal name appears in any workflow, script or doc.

## Consequences
- Adding an operator: add them to the team, add their login to `LOOM_OPERATORS`, re-run warp
  (it confirms the two match). All from a phone browser.
- No new credential in agent runs, no extra jobs: the guardrail cost is unchanged.
- `LOOM_OPERATORS` is still a list of logins. It is a mirror, checked by warp, not the source;
  if that ever feels wrong, a privileged flow with org *Variables: write* could write it from the
  team (another App, ADR 0006), at the price of a stronger permission.
- The warp App gains org Members: read. If its key leaks, the extra exposure is reading the
  org's membership, most of which is visible to members anyway.
- Rejected: B puts a key in every agent run and a runner on every comment; C ties authority to
  repo admin (which includes every org owner) and still needs a list for needle.
