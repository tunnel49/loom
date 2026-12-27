Open this only to question [the decision](adr.md). It is the record as first written, with its later
amendments. Where the two differ, `adr.md` holds.

# 0008 — Planning as code: the planning flow applies issue types and the Loom Project

Date: 2026-12-09 · Status: accepted (operator: "fully IaC with no clickops"; a new App rather
than growing repo-setup's; role names per #39, 2026-12-09). Amended by what shipped (#59-#72):
repo-setup links repos to the Project (it has the repo rights) and planning only reports repos
not linked yet; the repos are those with the `loom` topic; the REST API can now delete views, so
views follow the config exactly (a differing view is made again, unlisted views are deleted);
the Project's Status options are set to the issue statuses so the two stay in sync.
Amended 2026-12-22 ([#344](https://github.com/tunnel49/loom/issues/344)): Tackler keeps the Project's
title, short description, Status options and views; planning no longer reads or sets them.
Amended 2026-12-27 ([#920](https://github.com/tunnel49/loom/issues/920)): Tackler keeps the issue types and
issue fields too; planning no longer reads or sets them

## Context
Planning runs on GitHub issues and one org-level GitHub Project (#25, #30). The issue model in
#32 needs org issue types (Theme, Proposal, Story, Bug, Change). Both are org settings, which
ADR 0006 left manual. The operator wants them declared in loom and applied by a workflow,
without granting broad org admin, and without one App collecting every admin permission as
privileged flows accumulate.

GitHub has narrow org permissions for exactly this: **Issue types** and **Projects**. Neither
reaches members, billing, Actions settings or repo settings. What the API can do (2026-12):

| Thing | API |
|---|---|
| Issue types | create, update, enable/disable, delete (REST `orgs/{org}/issue-types`) |
| Project | create, update, link repos, add items (GraphQL) |
| Views | create with layout, filter, grouping (REST, API version 2026-03-10); read (GraphQL); **no update or delete** |
| Built-in workflows (auto-add, item closed → Done, …) | read enabled state (GraphQL); **no way to switch on or off** |

## Decision
- A new privileged flow, **planning** (ADR 0006 pattern; role name per #39): workflow `planning.yaml`, script
  `scripts/planning.sh`, environment `planning`, App **`tunnel49-loom-planning`** with organization
  **Issue types** and **Projects** (read and write) and repository **Issues** (read). This is
  the first App with org permissions; ADR 0006 point 4 ("no organization permissions by
  default") still holds for every other flow. repo-setup is unchanged.
- `config/planning.json` declares the issue types, the Project, its linked repos, its views and
  the expected state of its built-in workflows. The planning flow applies it.
- What the API can't change is **reported as drift** (a warning in the run and its summary), not
  silently ignored: views are created when missing and compared when present; workflows are
  compared. Issue types and views that exist but aren't declared are reported, never deleted.
- Auto-add stays off (it can't be switched by API). Each planning run adds the open issues of the
  linked repos; continuous adding is #31.
- Setting the type on existing issues is a one-off migration, not config.

## Consequences
- Setup: one more App and environment (docs/setup.md), until App creation is scripted with
  manifests (ADR 0009).
- Changing an existing view means renaming it in config (a new view is created) and deleting the
  old one in the UI; the next run reports the old one until then.
- A leaked planning key reaches org issue types and every org Project, but no repo settings, code,
  members or secrets. A leaked repo-setup key still reaches no org settings.
