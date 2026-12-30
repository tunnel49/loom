Open this only to question [the decision](adr.md). It is the record as first written, with its later
amendments. Where the two differ, `adr.md` holds.

# 0007 — Operators are a repository role, not a username

Date: 2026-12-09 · Status: accepted (operator chose the role, not a team, 2026-12-09). Amended
2026-12-22 ([#365](https://github.com/tunnel49/loom/issues/365)): for the sandbox's steps, Write in
loom is enough, both to start a step and for the text of the issue it works on. Only those trusted
with loom's code get Write there, the account Loom's own Claude sessions use among them. implement,
fix, chat and merge still ask for Admin or Maintain. Amended 2026-12-21
([tackler#118](https://github.com/tunnel49/tackler/issues/118)): the organization's ruleset for `main`
has no bypass list, so point 5 is about `loom-main` alone, which now only adds the required checks.
Amended 2026-12-30 ([#1111](https://github.com/tunnel49/loom/issues/1111)): where Tasks are signed, the sandbox's steps that
build, correct or review one also need the approval of an Admin or a Maintainer of the Task's repository

## Context
Authority in Loom is one person: the org variable `LOOM_OPERATOR` holds a GitHub login, every
agent checks `github.actor == vars.LOOM_OPERATOR` in its job `if:`, repo-setup puts that user
(`actor_type: User`) on the `loom-main` ruleset's bypass list, and the `repo-setup` environment names
that user as required reviewer. The owner wants authority to come from a role instead. It will
still be one person, but config should name a role, not a person, and adding an operator should
be an access change, not an edit across workflows.

What matters for the design:

- **What the gate protects.** `loom:queued` is not just a label: it spends Claude credits and
  hands public issue text to an agent that writes code with a write token. The same goes for an
  `@claude` comment. So the bar is "may change this repo's code and settings", not "may label
  issues": GitHub's **triage** role can add labels, so a label alone is too weak.
- **`GITHUB_TOKEN` can read a user's role on its own repo:**
  `GET /repos/{repo}/collaborators/{user}/permission` needs only Metadata: read. Its
  `role_name` is `admin`, `maintain`, `write`, `triage` or `read` (`permission` maps maintain to
  write, so it's not used). It can't read org team membership (that needs org Members: read).
- **Job `if:` can't call an API**, but the agent job's first step can. A failing first step
  ends the job before any label change, checkout of secrets into Claude, or Claude step.
- **Rulesets understand roles:** bypass actors can be `RepositoryRole` (and `Team`,
  `OrganizationAdmin`). Environment required reviewers can be users or teams, not roles.

Options considered:

| Option | Check | Cost |
|---|---|---|
| A. Team + mirrored list variable | `if:` against `LOOM_OPERATORS` | still a list of logins to keep in step with the team |
| B. Live team lookup | API call with a new App key (org Members: read) | an App key in every agent run, in every repo |
| **C. Repo role, checked in the job** | `if:` filters on the event, first step checks the actor's role | a runner starts for every matching event (seconds; free on public repos) |

## Decision
Option C. **An operator is anyone with the Admin or Maintain role on the repo.**

1. **Job `if:`** keeps only cheap event filters: label name `loom:queued` (implement), `@claude`
   in the comment (chat), branch prefix `implement/`, not a fork, and so on. No username.
2. **First step of the agent job: guard.** With `GITHUB_TOKEN`, read the actor's `role_name`
   on `github.repository`; continue only for `admin` or `maintain`, else fail the job, so a
   refused attempt shows as a red run. fix uses it as a soft check (`fail: "false"`) and
   merge applies the same rule inline in its gate, since their skips are routine.
   No extra job, nothing before it. The step is shared as a small composite action in loom
   (`.github/actions/operator`), input `user`, so every workflow uses the same rule.
3. **Who holds the role:** org owners have Admin on every repo; the org's base permission is
   read (setup.md). Adding an operator = give them Maintain (or Admin) on the repo, or give a team
   Maintain on the factory repos if there are ever several. Nobody's name is in config.
   This also matches what the role already allows: an Admin or Maintainer can edit the
   workflows anyway, so the guard gives them no new power.
4. **Per agent:**
   - **implement:** `if:` label is `loom:queued`; guard on `github.actor` (who added the label)
     before `loom:working` is set.
   - **chat:** `if:` comment contains `@claude`, not a fork; guard on `github.actor`.
     `include_comments_by_actor` becomes `${{ github.actor }},claude[bot],github-actions[bot]`:
     the operator who asked, plus Loom's bots (with one operator this is the same list as today).
   - **fix** (actor is claude[bot]): `if:` unchanged apart from dropping the variable. Its
     gate step checks the ci run's starter is claude[bot] or passes the guard, and that the
     issue is `loom:working`, and the PR was opened by claude[bot] (login and type `Bot`).
     Because triage can add labels by hand, the gate also checks the
     issue's events: the latest `labeled loom:working` must be by `github-actions[bot]` (implement,
     which only sets it after an operator's `loom:queued`) or by an operator (restarting fix
     by hand, docs/usage.md).
   - **merge** (review path): the guard on the reviewer. Merge rule for the head commit: at
     least one operator's latest review approves that commit and no operator's latest review
     requests changes (roles checked per reviewer). With one operator this is today's rule.
     Workflow_run path: ci's starter is claude[bot] or passes the guard. **tidy**: the guard
     on the merger (a merge already needs write; the guard keeps the rule uniform).
   - **repo-setup / ops:** guard on `github.actor` in loom before the environment step.
5. **Ruleset bypass:** repo-setup sets `bypass_actors` to `RepositoryRole` Maintain and Admin
   (`actor_id` 2 and 5), `bypass_mode: pull_request`. The ids are confirmed on loom-e2e when
   implementing. No user id lookup, no org permission for the repo-setup App.
6. **Environment reviewer** (`repo-setup`, future flows): roles aren't allowed there and no team is
   created, so the owner stays the required reviewer as a user. It is a GitHub setting, not repo
   config, and it only gates the privileged flows.
7. **Removal:** `LOOM_OPERATOR` and every reference are deleted once the workflows are switched;
   repo-setup no longer reads it.

## Consequences
- Operator = repo role, GitHub's own access model. Adding one is a Settings → Collaborators
  and teams change (phone browser), per repo or via a team.
- Every org owner is an operator. Today that is only the owner; anyone made an org owner later
  could run the factory.
- A stranger's `@claude` comment or a triager's label starts a runner that stops in the guard
  step after a few seconds. Free on public repos; no credits, no Claude step.
- The check moves from `if:` into a step, so a refused run shows as a short failed run
  instead of a skipped job. Bots are still filtered in `if:` (no runner).
- chat no longer feeds other operators' comments into context, only the asker's and the bots'.
- Rejected: A keeps a list of logins; B puts an App key in every agent run.
