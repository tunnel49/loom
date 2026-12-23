Open this only to question [the decision](adr.md). It is the record as first written, with its later
amendments. Where the two differ, `adr.md` holds.

# 0013 — intake puts new issues on the project

Date: 2026-12-10 · Status: accepted (chosen 2026-12-10). Note 2026-12-23: GitHub starts the
15-minute sweep only a few times a day, so an issue in another repo can wait for hours

## Context
Only planning added issues to the Loom Project. It adds every open issue of the Loom repos that
is missing, but it runs only when the operator starts it and approves it, so issues opened
in between (#79 onwards) weren't on the project. GitHub's built-in "Auto-add to project"
workflow doesn't fit. The Free plan allows one, it covers one repo, it adds no existing issues,
and it can only be set in the UI.

## Decision
- A new workflow, **intake** (`intake.yaml`, `scripts/intake.sh`), runs in loom:
  - When an issue is opened or reopened in loom, it adds that issue at once.
  - Every 15 minutes, it sweeps every Loom repo (topic `loom`, `config/planning.json`) and adds
    any open issue that isn't on the project. This covers product repos, transferred issues
    and missed events, with no caller or key in each product repo.
  - An open issue on the project without a Status, whoever added it, gets the Status Backlog. A
    Status that is set is never changed (added 2026-12-22,
    [#361](https://github.com/tunnel49/loom/issues/361)): the project's own "Item added to
    project" is off, since it put every issue in Todo, and nothing else sets a first Status.
- It runs as a new App, `tunnel49-loom-intake` (`apps/intake.json`), with Issues: read and,
  for the organization, Projects: read and write.
- There is **no approval**. The run only adds issues to the project, which planning's
  approved Apply would add anyway. An approval on every new issue would stall the project.
- GitHub has no permission narrower than Projects: write, so the key could also edit the
  project's fields and views. To contain that:
  - The key is in environment `intake`. That environment has no reviewer and is limited to
    `main`, and the job refuses any other ref. Only workflows that passed review onto `main`
    can use it. PRs and forks can't reach it.
  - Issue text never reaches a command. Only the issue's node id and number from the event
    are used, through env.
  - `workflow_dispatch` is limited to operators (ADR 0007).
- The job uses `deployment: false`, so the sweep's runs don't each create a deployment record.

## Consequences
- planning still adds missing issues on its runs, so a project made from scratch is complete
  before intake's first sweep.
- "Auto-add to project" stays off (`config/planning.json`).
- An issue in a product repo can take up to about 15 minutes to appear. GitHub can delay
  scheduled runs.
- The App is created like the others, from the bootstrap page and app-setup (ADR 0009), and
  (app-drift's weekly sweep checked it until it was retired, #102.) Until it exists, intake fails with a message saying what to create.
