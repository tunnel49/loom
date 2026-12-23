Open this only to question [the decision](adr.md). It is the record as first written, with its later
amendments. Where the two differ, `adr.md` holds.

# 0010 — Role names: Loom is the product, its parts are named by role

Date: 2026-12-09 · Status: accepted (approved in #39, 2026-12-09). Amended 2026-12-13
([#160](https://github.com/tunnel49/loom/issues/160)): Loom's Apps will be named `t49-loom-<role>`. Until
`scripts/app-setup.sh` accepts that name, a new App is still called `tunnel49-loom-<role>`: the script
refuses any other, after GitHub's one-time code is used

## Context
Every component had a weaving pet name (shuttle, darner, needle, batten, reed, warp, heddle,
`weft:*`). With more workflows, Apps and labels, the names stopped saying what anything does:
knowing "heddle" didn't tell you it was the App with org Project permissions. Proposal: #39.

## Decision
Name it like a product, the way Docker has `docker run`: **Loom** is the product name, and
everything inside it is named by role. A future separate component (today's "jacquard"
placeholder) gets its own product name. One role name per thing, used for its workflow
`<role>.yaml`, script `scripts/<role>.sh`, environment `<role>`, App `tunnel49-loom-<role>` and
branch prefix `<role>/`.

| Before | After |
|---|---|
| shuttle | implement (branches `implement/<issue>-<slug>`) |
| darner | fix |
| needle | chat (branches `chat/issue-<n>-…`) |
| batten | merge |
| reed | ci (workflow and job `ci`, the required check) |
| warp | repo-setup (App `tunnel49-loom-repo-setup`, environment `repo-setup`) |
| heddle, treadle, apps-drift (never merged) | planning, app-setup, app-drift |
| `weft:queued` / `weft:weaving` / `weft:snagged` | `loom:queued` / `loom:working` / `loom:stuck` |
| draft (template repo) | loom-template |

Labels carry the product prefix `loom:` so they sit clearly next to other tools' labels.

## Consequences
- Transition: `shuttle.yml`, `darner.yml`, `needle.yml` and `batten.yml` stay as thin callers
  of the new workflows so product repos that call them keep working; `batten.yml` keeps `reed`
  as the default check. They are removed once `loom-e2e` and `loom-template` call the new names.
- repo-setup renames `weft:*` labels in place, keeping them on their issues, and requires the
  check `reed` instead of `ci` while a repo still has `reed.yml` and no `ci.yaml`.
- In-flight PRs on `shuttle/*` branches are not picked up by fix or merge; finish them by hand.
- The existing `tunnel49-loom-warp` App and `warp` environment are replaced by
  `tunnel49-loom-repo-setup` and `repo-setup`, created with app-setup (ADR 0009); then the old
  App and environment are deleted.
- ADR file names and titles were updated with the names; their dates and decisions are unchanged.
