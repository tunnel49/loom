# 0008 — Planning as code: issue types and the Loom Project applied by warp

Date: 2026-12-09 · Status: accepted (operator: "fully IaC with no clickops", 2026-12-09)

## Context
Planning runs on GitHub issues and one org-level GitHub Project (#25, #30). The issue model in
#32 needs org issue types (Theme, Proposal, Story, Bug, Change). Both are org settings, which
ADR 0006 left manual. The operator wants them declared in loom and applied by a workflow, with
no clicking in settings, and without granting broad org admin.

GitHub has narrow org permissions for exactly this: **Issue types** and **Projects**. Neither
reaches members, billing, Actions settings or repos. What the API can and can't do (2026-12):

| Thing | API |
|---|---|
| Issue types | create, update, enable/disable, delete (REST `orgs/{org}/issue-types`) |
| Project | create, update, link repos, add items (GraphQL) |
| Views | create with layout, filter, grouping (REST, API version 2026-03-10); read (GraphQL); **no update or delete** |
| Built-in workflows (auto-add, item closed → Done, …) | read enabled state (GraphQL); **no way to switch on or off** |

## Decision
- `config/planning.json` declares the issue types, the Project, its linked repos, views and the
  expected state of its built-in workflows. `scripts/planning.sh` applies it; warp runs it as
  the task **Apply planning** (`warp.sh --planning`), approved per run like every warp task.
- The `tunnel49-loom-warp` App gets two org permissions: **Issue types** and **Projects** (read
  and write). This amends ADR 0006 point 4 ("no organization permissions") for these two only.
- Repo tasks mint a token narrowed to repo Administration, Contents and Issues, so only Apply
  planning can use the org permissions. Apply planning's token is not narrowed, because
  `actions/create-github-app-token` has no input for the Issue types permission.
- What the API can't change is **reported as drift** (a warning in the run and its summary),
  never silently ignored: views are created when missing and compared when present; workflows
  are compared. Issue types and views that exist but aren't declared are reported, not deleted.
- Auto-add stays off (it can't be switched by API). Each Apply planning run adds the open issues
  of the linked repos; continuous adding is #31.
- Setting the type on existing issues is a one-off migration, not config.

## Consequences
- Bootstrap: two org permission changes on the existing App, accepted on its installation
  (docs/setup.md). App permissions themselves can't be changed by API; a manifest-based
  bootstrap and a drift check for App permissions are follow-up work.
- Changing an existing view means renaming it in config (a new view is created) and deleting the
  old one in the UI, which the next run reports until it's done.
- The warp App can now change org issue types and every org Project. A leaked key reaches those,
  but still no org settings, members or secrets.
