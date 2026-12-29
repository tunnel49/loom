# Setup: the tunnel49 org and Loom repos

> **Partly out of date (2026-12-23).** Tackler is taking over the settings, labels and rulesets
> ([tackler#221](https://github.com/tunnel49/tackler/issues/221)), so "Setup · Repo settings" isn't run on
> existing repos any more. The approval, squash and history rules for `main` come from the organization's
> ruleset `default-branch`, which has no bypass list, and release tags are kept by `release-tags`. Both were
> made by hand ([tackler#118](https://github.com/tunnel49/tackler/issues/118)). `loom-main` adds the required
> checks.

How the `tunnel49` org and every Loom repo are configured, so a new product repo (or a rebuilt
org) can be set up from this page alone, and agents know what to expect.

Loom is cloud-only: nothing here needs a local checkout. Two workflows in this repo run
`scripts/repo-setup.sh` through the same Plan / Approve / Apply job (`ops.yaml`), App and
environment (`repo-setup`). Both are safe to re-run:

| Workflow | What it does |
|---|---|
| **Setup · Repo settings** (`repo-setup.yaml`): repo name (default `loom`) | Sets up an existing repo: `loom` gets the control profile (its own `ci` once it has `ci.yaml`); any other repo, `loom-template` included, the product profile |
| **Setup · Create a repo** (`repo-create.yaml`): repo name + template | Creates a public product repo from the template (default `loom-template`), then sets it up. Template `none`: the repo starts empty with a README, and `ci` is required once it has `ci.yaml`; `loom-template` itself is created this way, with **Template repository** ticked. A template that doesn't exist, or isn't marked as one, stops the plan |
| Template repository (box, in both) | Also turns on the repo's Settings → General → Template repository. Unticked, that setting is left as it is |

Only an operator (Admin or Maintain on `loom`, ADR 0007) can run it. Org settings change rarely and are clicked
by hand ([Org settings, by hand](#org-settings-by-hand)). Everything on this page works from a
phone browser; when a machine is at hand, `scripts/repo-setup.sh` can also be run directly with an
org owner's `gh` login, including `scripts/repo-setup.sh --org tunnel49` for the org settings.

### Privileged flows (ADR 0006)

repo-setup is the first **privileged flow**: a `workflow_dispatch` workflow in loom that needs more
than `GITHUB_TOKEN`. Each flow `<flow>` has its own GitHub App `tunnel49-loom-<flow>` with only the
permissions it needs, and its own environment `<flow>` that only `main` can use and where every
run waits for the operator's Approve. The shared steps are in `.github/workflows/ops.yaml`.

| Flow | App | Repository permissions | Changes |
|---|---|---|---|
| repo-setup | `tunnel49-loom-repo-setup` | Administration, Contents, Issues: read and write. **Organization**: Projects: read and write | repo settings, labels, rulesets; links the repo to the Weave Project; creates repos from `loom-template` |
| planning | `tunnel49-loom-planning` | Issues: read. **Organization**: Issue types, Issue fields, Projects: read and write (ADR 0008) | the Weave Project's items, from `config/planning.json`; issue types and fields are Tackler's, and planning no longer uses those two permissions |

The Plan job of both flows uses one more App, `tunnel49-loom-readonly` (environment `readonly`,
no reviewer): read-only Administration, Contents, Issues, Issue types, Issue fields and Projects (ADR 0012).

Setting up a flow by hand, here for repo-setup (once; works in a phone browser). Prefer
[Creating an App from its manifest](#creating-an-app-from-its-manifest-adr-0009), which does steps 1, 2 and 4 for you:

1. **Create the App**: Org → Settings → Developer settings → GitHub Apps → New GitHub App.
   - Name `tunnel49-loom-repo-setup`, homepage `https://github.com/tunnel49/loom`.
   - Webhook: untick Active.
   - Repository permissions: as in the table (Metadata read is added automatically).
     Organization permissions: only Projects (read and write), to link the repo to the Weave
     Project. No account permissions.
   - Where can this App be installed: Only on this account. Create.
2. **Key**: on the App's page, note the **Client ID**, then Private keys → Generate a private key
   (a `.pem` file downloads).
3. **Install**: the App's page → Install App → `tunnel49` → All repositories.
4. **Environment**: `tunnel49/loom` → Settings → Environments (left sidebar) → New
   environment → Name `repo-setup` → Configure environment. On the page that opens:
   - Tick **Required reviewers**, add yourself, leave **Prevent self-review** unticked (you
     approve the runs you start) → **Save protection rules**.
   - **Deployment branches and tags**: choose **Selected branches and tags** → **Add deployment
     branch or tag rule** → Ref type **Branch**, name pattern `main` → **Add rule**.
   - **Environment secrets** → **Add Secret**: name `APP_PRIVATE_KEY`, value = the whole
     contents of the `.pem` file, including the `-----BEGIN` and `-----END` lines →
     **Add secret**. Then delete the downloaded file.
   - **Environment variables** → **Add Variable**: name `APP_CLIENT_ID`, value = the Client ID →
     **Add variable**.
5. **Run**: Actions → "Setup · Repo settings" → **Run workflow** (Repo names is `loom` by default;
   type another name, several separated by commas, e.g. `loom, loom-e2e`, or `all` for loom and
   every repo with the `loom` topic: one plan, one approval, each line naming its repo), or "Setup · Create a repo" for a new one (type its name, e.g.
   `loom-e2e`) → **Run workflow**. The run is named after the repo, e.g. "repo-setup: loom-e2e".
   Open the run. The **Plan** job lists exactly what the run will change (or "No changes", and
   then there is nothing to approve). Read it on the run page, then **Review deployments** →
   tick `repo-setup` → **Approve and deploy**. Apply checks that nothing changed since the plan
   (ADR 0012). Without the `tunnel49-loom-readonly` App the plan says it's unavailable.
   The readonly token can't see a repo's merge settings or a ruleset's bypass list, so the plan
   lists them under "Not changed by this run" and Apply is offered even when nothing else
   differs ("Nothing to change in what the plan could read"). Approve it to have Apply check
   them; its summary names anything it changed that the plan didn't show.

On a phone, use the browser (the GitHub mobile app has no repo or org settings); if a settings
page is cramped, switch the browser to its desktop site. The `.pem` step is easiest where the
file downloaded: open it in a text viewer, select all, copy, paste into the secret.

**planning** is set up the same way, with name `tunnel49-loom-planning`, the permissions in the
table and environment `planning`. Run it from Actions → "Setup · Project items" →
**Run workflow**, read the plan, then Approve. It applies `config/planning.json`:
finds the Weave Project by `project.number` (a rename doesn't change
it) and adds the open issues of every repo with the `loom` topic. Apply isn't held to the
issues the plan listed to add: intake adds them too, without approval, so Apply adds whichever
are still missing when it runs (#221). Any other difference from the plan still stops it. With no number in the config it creates the
project and its log says which number to add. The project's title, short description, Status
options and views are not planning's: Tackler keeps them, from its
[config/github/projects.yaml](https://github.com/tunnel49/tackler/blob/main/config/github/projects.yaml)
([#344](https://github.com/tunnel49/loom/issues/344)), and the organization's issue types and issue fields, from its
[config/github/issues.yaml](https://github.com/tunnel49/tackler/blob/main/config/github/issues.yaml). Linking a repo to the
Project is done by repo-setup, which has the repo rights; the plan lists repos not linked yet.
The Project's built-in workflows (auto-add, item closed → Done, …) can't be switched by the
API: they are compared with the config and differences are listed as steps by hand.

### Creating an App from its manifest (ADR 0009)

The manifests in `apps/` define every flow App. To create one (phone browser):

1. Once per org: loom → Settings → **Pages** → Build and deployment → Source **GitHub Actions**.
   Then Actions → **Site · Publish pages** → Run workflow (it also runs whenever `site/` changes on `main`).
   Only `site/` is published; the page is https://tunnel49.github.io/loom/apps/.
2. Once per org, first: on that page tap **Create tunnel49-loom-app-setup** → **Create GitHub
   App**, copy the code, then Actions → **Setup · Create an App** → Run workflow, paste the
   code. Open the run and its job: the step that waits for you is named **Waiting for you: …**
   and says what to do, with the link or code.
   First tick **Enable Device Flow** on the App's page and install it on **loom only**, then
   enter the code shown at github.com/login/device.
   The run ends with the line to put in `settings.env` on the branch `environment`
   ([Settings](#settings)): the other Apps can be set up once that is merged.
3. Per flow App: on the page tap **Create tunnel49-loom-<flow>**, then app-setup with the code
   (nothing to choose: the run reads the flow from the App's name). The **Waiting for you** step
   then names the install link and the sign-in code (enter it at github.com/login/device); the
   run finishes once you've signed in and it sees the installation.
4. Run the flow.

If an app-setup run fails before it stores the key (for example nobody signed in within the 15
minutes the sign-in code lasts), the App exists but has no key, and the one-time code can't be
used again. The run's error says so. Start over: delete the App (its page → **Advanced** →
**Delete GitHub App**), tap **Create** on the bootstrap page again and run app-setup with the
new code. Until then, a flow that needs the App says it isn't set up.

Every privileged run compares its own App with its manifest and warns when they differ (app-drift,
ADR 0009). The weekly check of every App was retired (#102); one is planned in Tackler
(tunnel49/tackler#156). To change an App's permissions: change `apps/<flow>.json` in a PR, then the
App's settings → Permissions & events → Save, then accept on Org → Settings → GitHub Apps.

### The App of finalize

The sandbox's last job pushes and opens pull requests as `tunnel49-loom-finalize`
(`apps/finalize.json`). No private key is stored for it: the App trusts the identity token of that one
job ([workload federation](https://docs.github.com/en/apps/creating-github-apps/registering-a-github-app/creating-a-workload-federation-policy-for-a-github-app),
in public preview), so app-setup has no part in it. There is no API for the policy. Once, by an owner of
the organization:

1. **Create it:** open [this filled-in form](https://github.com/organizations/tunnel49/settings/apps/new?name=tunnel49-loom-finalize&url=https%3A%2F%2Fgithub.com%2Ftunnel49%2Floom&description=Loom%20finalize%3A%20pushes%20a%20sandboxed%20step%27s%20checked%20patch%20to%20a%20branch%20and%20opens%20its%20pull%20request%20%28loom%23358%29&public=false&webhook_active=false&contents=write&pull_requests=write).
   Repository permissions: Contents and Pull requests, read and write; Metadata, read. Webhook off, only
   on this account. **Create GitHub App**.
2. **Trust the job:** on the App's page, **Credentials** → **Workload federation** → **New policy**, name
   `finalize`, the issuer as it is. Repository `tunnel49/loom`, workflow file
   `.github/workflows/sandbox.yaml`, branch `main`, selected events: `workflow_dispatch` only. Add the
   claim `job_workflow_ref`, equal to
   `tunnel49/loom/.github/workflows/finalize.yaml@refs/heads/main`: without it, the job the agent runs in
   could sign in as the App too. (The form refuses `environment` and takes `environment_node_id` instead: loom#387.) **Create policy**.
3. **Install it:** **Install App** → `tunnel49` → **All repositories**, so a new repo has it from the start. It
   skips no rule: its pull requests need their approval as any other
   ([decision 0009 in tackler](https://github.com/tunnel49/tackler/blob/main/docs/decisions/0009-apps-on-all-repositories/adr.md)).
4. **Name it here:** its client ID, on the App's page, goes in `settings.env` on the branch
   `environment` as `FINALIZE_CLIENT_ID` ([Settings](#settings)).

### The App that merges

`factory-merge.yaml` merges the factory's checked pull requests as `tunnel49-loom-merge` (`apps/merge.json`),
without a person's approval ([decision 0026](decisions/0026-an-app-merges-in-factory-repos/adr.md)). It has no
private key either. Once, by an owner of the organization:

1. **Create it:** open [this filled-in form](https://github.com/organizations/tunnel49/settings/apps/new?name=tunnel49-loom-merge&url=https%3A%2F%2Fgithub.com%2Ftunnel49%2Floom&description=Loom%20merge%3A%20merges%20the%20factory%27s%20checked%20pull%20requests%20in%20factory%20repositories%20%28loom%23428%29&public=false&webhook_active=false&contents=write).
   Repository permissions: Contents, read and write; Metadata, read; nothing else, since the workflow reads with
   its own token. Webhook off, only on this account. **Create GitHub App**.
2. **Trust the workflow:** on the App's page, **Credentials** → **Workload federation** → **New policy**, name
   `merge`, the issuer as it is. Repository `tunnel49/loom`, workflow file
   `.github/workflows/factory-merge.yaml`, branch `main`, selected events: `workflow_dispatch` only. No other
   claim is needed: the file runs no agent, and is started directly. **Create policy**.
3. **Install it:** **Install App** → `tunnel49` → **Only select repositories** → `loom-e2e` and `loom`, never
   all. Its bypass counts wherever it is installed, so a repository without it always needs an approval. In
   `loom` it merges nothing until the list names it and what may merge there
   ([#306](https://github.com/tunnel49/loom/issues/306)). Never `tackler`.
4. **Name it here:** its client ID goes in `settings.env` on the branch `environment` as `MERGE_CLIENT_ID`
   ([Settings](#settings)).

It can merge only once it is on the bypass list of the organization's ruleset `approval`, **For pull requests
only**, and of no other ruleset. For another repository, install it there and add the repository to
`config/factory-repositories.yaml`.

### An App that trusts a workflow

intake, audit-dispatch, sessions and temple's audit have no private key either. Each App trusts one workflow file on `main`:

| App | Repository | Workflow file | Events |
|---|---|---|---|
| `tunnel49-loom-intake` | `tunnel49/loom` | `.github/workflows/intake.yaml` | `issues`, `workflow_run`, `schedule`, `workflow_dispatch` |
| `tunnel49-loom-audit-dispatch` | `tunnel49/loom` | `.github/workflows/audit-dispatch.yaml` | `workflow_run`, `schedule`, `workflow_dispatch` |
| `tunnel49-loom-sessions` | `tunnel49/loom` | `.github/workflows/build.yaml` | `workflow_dispatch` |
| `tunnel49-temple-audit` | `tunnel49/temple` | `.github/workflows/audit.yaml` | `workflow_dispatch` |

An App is named after what it may do, and each of its policies after the repository and the workflow that may use it,
as in `loom/build`. A second workflow that needs the same rights gets its own policy on the same App. One that needs
other rights gets its own App, since a policy can't limit what a run asks for. Older policies keep their names.

Once, by an owner of the organization: create the App with the permissions in `apps/<role>.json`. On its page,
**Credentials** → **Workload federation** → **New policy**: the name as above, the issuer as it is,
branch `main`, and the repository, the workflow file and **selected events** from the table. **Create policy**.
Then install it, and put its client ID in `settings.env` on the branch `environment` ([Settings](#settings)).
Never generate a private key for an App that has none: GitHub doesn't let an App's last key be deleted.

For sessions, open [this filled-in form](https://github.com/organizations/tunnel49/settings/apps/new?name=tunnel49-loom-sessions&url=https%3A%2F%2Fgithub.com%2Ftunnel49%2Floom&description=Loom%20sessions%3A%20saves%20each%20agent%20session%20on%20the%20issue%20it%20worked%20on%20%28loom%23897%29&public=false&webhook_active=false&issues=write)
and install the App on **All repositories**. Its client ID is the setting `SESSIONS_CLIENT_ID`: the build job signs in as the App
with it, before it saves a session on an issue in another repository than loom. Without it, such a session is refused and
warned about. Any job of `build.yaml` on `main` can write to issues in all our repositories through the App, so that file never
runs an agent.

If a key may have leaked: the App's page → Private keys → delete it, generate a new one and
replace the secret. App keys don't expire; the tokens they mint last an hour.

### The environment that approves a Task

[`approve-task.yaml`](../.github/workflows/approve-task.yaml) shows a Task, waits for a person and signs a copy of what
was shown. What makes it wait is an environment, set by hand until Tackler can do it
([tackler#324](https://github.com/tunnel49/tackler/issues/324)). It needs an admin of loom:

1. Open [New environment](https://github.com/tunnel49/loom/settings/environments/new), name it `approve-task` and choose
   **Configure environment**.
2. **Required reviewers:** tick it and add the people who may approve Tasks. No bot, and not the account that Claude's
   sessions use. Leave **Prevent self-review** unticked, or whoever starts a run can't approve it.
3. **Allow administrators to bypass configured protection rules:** untick it.
4. **Save protection rules.**
5. **Deployment branches and tags:** choose "Selected branches and tags" and add the branch `main`.

It holds no secret. Without a reviewer the run doesn't wait, but it doesn't sign either.

### Settings

What belongs to one organization is in `settings.env` on the branch
[`environment`](https://github.com/tunnel49/loom/tree/environment), and its README says what each setting
is: the Google project and sign-in provider, the key of the sandbox's artifacts, and the client IDs of
app-setup's Apps and of those without a key. The branch holds no code and is protected as `main` is. It is public, so
it holds no secret. To change a setting, open a pull request to that branch; the next run uses it. Why:
[decision 0011 in weave](https://github.com/tunnel49/weave/blob/main/docs/decisions/README.md).

## Plan

Free vs Team decides one thing: org-level rulesets are a Team/Enterprise feature
([About rulesets](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets)).
Repo rulesets work on public repos on GitHub Free. Loom therefore uses **repo rulesets applied by
repo-setup**, which works on either plan. Moving them to one org ruleset is only worth it on Team.

Current plan: **TODO, check** Org → Settings → Billing and licensing.

## Inventory

| Setting | Level | Applied by | Plan |
|---|---|---|---|
| Default `GITHUB_TOKEN` permissions = read | org | manual (or `repo-setup.sh --org` locally) | any |
| Actions may create or approve PRs = **off** | org | manual (or `repo-setup.sh --org` locally) | any |
| Fork PR workflows: approval for all outside contributors | org | manual (or `repo-setup.sh --org` locally) | any |
| Allowed actions: GitHub-owned, `anthropics/*`, `tunnel49/*`, `oven-sh/setup-bun@*` | org | manual (or `repo-setup.sh --org` locally) | any |
| Base member permission = read; members can't create repos | org | manual (or `repo-setup.sh --org` locally) | any |
| Secret `CLAUDE_CODE_OAUTH_TOKEN` (ADR 0003) | org | manual | any |
| Operators: Admin or Maintain role on each repo (ADR 0007); org owners have Admin | org / repo | manual (owner: nothing to do) | any |
| Claude GitHub App installed on all repos | org | manual | any |
| Require 2FA | org | manual | any |
| App `tunnel49-loom-repo-setup` + environment `repo-setup` (ADR 0006) | org + `loom` | `app-setup` from `apps/repo-setup.json` (ADR 0009) | any |
| App `tunnel49-loom-planning` + environment `planning` (ADR 0008) | org + `loom` | `app-setup` from `apps/planning.json` (ADR 0009) | any |
| App `tunnel49-loom-readonly` + environment `readonly`, no reviewer: read-only token for the Plan step (ADR 0012) | org + `loom` | `app-setup` from `apps/readonly.json` (ADR 0009) | any |
| Environment `approve-task`: who may approve a Task ([loom#839](https://github.com/tunnel49/loom/issues/839)) | `loom` | manual: [The environment that approves a Task](#the-environment-that-approves-a-task) | any |
| App `tunnel49-loom-intake`, no private key: adds new issues to the Weave Project, with Status Backlog, and open pull requests (ADR 0013) | org | manual, once: [An App that trusts a workflow](#an-app-that-trusts-a-workflow) | any |
| App `tunnel49-loom-audit-dispatch`, no private key: starts audits in temple; installed on `temple` only (Proposal #110) | org | manual, once: [An App that trusts a workflow](#an-app-that-trusts-a-workflow) | any |
| App `tunnel49-loom-sessions`, no private key: saves each agent session on the issue it worked on, in the repositories other than loom; installed on all repositories ([loom#897](https://github.com/tunnel49/loom/issues/897)) | org | manual, once: [An App that trusts a workflow](#an-app-that-trusts-a-workflow) | any |
| App `tunnel49-temple-audit`, no private key: posts the `audit` check and comments its findings (Checks, Pull requests: read and write); installed on all repositories (Proposal #110) | org | manual, once: [An App that trusts a workflow](#an-app-that-trusts-a-workflow) | any |
| App `tunnel49-loom-finalize`, no private key: pushes a sandboxed step's patch and opens its pull request; installed on all repositories ([loom#358](https://github.com/tunnel49/loom/issues/358)) | org | manual, once: [The App of finalize](#the-app-of-finalize) | any |
| App `tunnel49-loom-merge`, no private key: merges the factory's checked pull requests without an approval; installed on selected repositories only ([loom#428](https://github.com/tunnel49/loom/issues/428)) | org | manual, once: [The App that merges](#the-app-that-merges) | any |
| App `tunnel49-loom-app-setup` (keyless; device flow), installed on `loom` and `temple` | org + `loom` | bootstrap page + `app-setup`; Enable Device Flow by hand | any |
| GitHub Pages source = GitHub Actions; `pages` workflow publishes only `site/` (bootstrap page) | `loom` | manual, once (source); `pages` workflow | any |
| Apps match `apps/*.json` | org | flow Apps checked on each privileged run by `app-drift --self`; the others not checked until tunnel49/tackler#156 | any |
| Issue types and issue fields | org | Tackler ([config/github/issues.yaml](https://github.com/tunnel49/tackler/blob/main/config/github/issues.yaml)) | any |
| Capture kind pinned to the Capture type | org | manual, once: no API pins a field to a type. Org → Settings → Planning → Issue fields → Capture kind → Pin to types: Capture → Save field | any |
| Project "Weave": title, short description, Status options, views | org | Tackler's stage `2-github` (tunnel49/tackler, `config/github/projects.yaml`) | any |
| Project "Weave": open issues of `loom`-topic repos and of repos listed in `project.repositories` (tackler, weave, dialekt) added | org | `planning` | any |
| Open pull requests of the same repos on the Weave Project, a draft In progress and a ready one In review, and the field `PR kind` set from the files each changes (the kinds are `pr_kinds` in `config/planning.json`; the field and its options are made by Tackler) | org | `intake`: when `pr-title` finishes on a pull request in loom, and in the sweep, each time for every repo (ADR 0013) | any |
| New issues of `loom`-topic and listed repos added to the Weave Project, with Status Backlog when they have none | org | `intake`: on open in loom, and every 15 minutes for every Loom repo (ADR 0013) | any |
| Repos linked to the Weave Project (not tackler, weave or dialekt, which repo-setup leaves alone) | repo | `repo-setup` | any |
| Project built-in workflows (auto-add, closed → Done) | org | not settable by API; `planning` compares them and lists steps by hand | any |
| Public repo, from the `loom-template` template | repo | "Setup · Create a repo" (repo-create) | any |
| Caller workflows, `ci`, `CLAUDE.md` stub | template | `tunnel49/loom-template` | any |
| PRs: collaborators only (ADR 0002) | repo | `repo-setup` | any |
| Issues: collaborators only (ADR 0002) | repo | `repo-setup` (GraphQL `issueCreationPolicy`) | any |
| Delete branch on merge; wiki off | repo | `repo-setup` | any |
| Merge: all methods on; squash and merge commits default to "Pull request title and description"; auto-merge off (on for loom, set by Tackler); main limited to squash by the ruleset (ADR 0005, 0011) | repo (control and product) | `repo-setup` | any |
| `pr-title` caller workflow (title and trailer check, ADR 0011) | repo | `loom-template`; loom has its own | any |
| Topic `loom`: marks a Loom repo; planning adds the open issues of every repo with it to the project (`org:tunnel49 topic:loom`) | repo | `repo-setup` | any |
| Labels `loom:queued`, `loom:working`, `loom:stuck`, `outdated` (an issue that no longer matches what was decided, kept as history), and `idea` (mirrors Capture kind Idea, so REST search finds ideas) | repo | `repo-setup` | any |
| Ruleset `loom-main` on the default branch | repo | `repo-setup` | Free: public repos only |
| Ruleset `backup` on `backup/*`: no updates, no deletion, no bypass | repo | `repo-setup` | Free: public repos only |
| Org-level ruleset instead of per-repo | org | not used | Team+ |
| Required workflows | org | not used | Team+ (via rulesets) |

Nothing here has an org-level default that new repos inherit, apart from the org settings
themselves: repo settings, labels and rulesets must be applied per repo, which is why repo-setup runs
for every new repo ("Setup · Create a repo" does both).

### Org settings, by hand

The parts repo-setup does not set. Each is a one-time step in the GitHub UI.

1. **Plan**: Org → Settings → Billing and licensing. Record it under [Plan](#plan).
2. **Claude token**: run `claude setup-token` wherever Claude Code is signed in to the
   operator's Max plan (this is the one step that needs the Claude CLI), then Org → Settings →
   Secrets and variables → Actions → New organization secret: `CLAUDE_CODE_OAUTH_TOKEN`,
   repository access: All repositories. Regenerate it when runs fail with 401.
   The sandbox's act job in loom uses it too, for its model proxy.
   Another secret in the same place, `PACKAGES_READ_TOKEN`, lets the sandbox's act job pull the
   agent's image: a classic token with only `read:packages`
   ([tackler#227](https://github.com/tunnel49/tackler/issues/227)), for the repositories whose
   jobs pull it (loom so far). Regenerate it when the act job's registry login is refused.
3. **Operators** (ADR 0007): an operator is anyone with the **Admin** or **Maintain** role on
   the repo. Org owners have Admin everywhere, so the owner needs no step. To add one:
   repo → Settings → Collaborators and teams → Add people → role **Maintain**. No variable.
4. **Claude GitHub App**: https://github.com/apps/claude → Configure → `tunnel49` →
   All repositories.
5. **2FA**: Org → Settings → Authentication security → Require two-factor authentication.
6. **Actions**: Org → Settings → Actions → General.
   - Policies: Allow all repositories; "Allow tunnel49, and select non-tunnel49, actions and
     reusable workflows" with "Allow actions created by GitHub" ticked and, under "Allow
     specified actions", `anthropics/*, tunnel49/*, oven-sh/setup-bun@*`.
   - Approval for running fork pull request workflows from contributors: "Require approval for
     all external contributors".
   - Workflow permissions: "Read repository contents and packages permissions"; **untick**
     "Allow GitHub Actions to create and approve pull requests".
7. **Members**: Org → Settings → Member privileges → Base permissions: Read; Repository
   creation: untick Public and Private.
8. **repo-setup**: create the `tunnel49-loom-repo-setup` App and `repo-setup` environment, see
   [Privileged flows](#privileged-flows-adr-0006).

Why **Actions may create or approve PRs is off**: Loom never needs it. implement opens PRs with
the Claude App token and merge only merges. With it on, any workflow could approve a PR with
`GITHUB_TOKEN` and meet the ruleset's review requirement.

Why **oven-sh/setup-bun** is allowed: `anthropics/claude-code-action` is a composite action that
calls it, and nested actions are checked against the allow list too. If an agent run fails with
"action is not allowed", add the named action to the list (step 6 above, and `scripts/repo-setup.sh --org`).

### Issues from strangers

repo-setup lets only collaborators open issues and pull requests (Settings → General →
Features → Issues → "Creation allowed by: Collaborators only", and the same for pull requests).
The issue setting is only in GraphQL: `Repository.issueCreationPolicy`, set with
`updateRepository(input: {issueCreationPolicy: COLLABORATORS_ONLY})` (GraphQL changelog,
2026-06-10 and 2026-07-07). The REST repo API has `pull_request_creation_policy` but no issue
equivalent. If the readonly App can't read the issue setting, the plan says so under "Not
changed by this run" and Apply sets it anyway.

Strangers can still comment on existing issues and PRs. That is acceptable because no agent acts
on them: every agent's first step checks that whoever caused the event has the Admin or Maintain role
(ADR 0007); a label alone isn't enough, since the Triage role can add labels. Before the issue setting, strangers could open
issues, and text from one still reaches an agent if the operator queues it, so only queue issues
you wrote or have read.

To shut strangers out of comments too for a while (e.g. if a repo gets spam), set an interaction limit, which
expires after at most six months: Org → Settings → Moderation → Interaction limits → Limit to
prior contributors or collaborators.

## Branch rules: the `loom-main` ruleset

repo-setup creates or updates (by name) one repo ruleset, `loom-main`, targeting `~DEFAULT_BRANCH`.
Branches such as `implement/*` and `chat/*` are not covered, so agents push there freely.

| Rule | Product repo | `loom` (`--control`) |
|---|---|---|
| Block deletion | yes | yes |
| Block force pushes | yes | yes |
| Require a pull request | yes | yes |
| Allowed merge method | squash only (ADR 0011) | squash only |
| Require linear history | yes | yes |
| Required approvals | 1, stale approvals dismissed on push | 1, stale approvals dismissed on push |
| Required checks, from GitHub Actions (app id 15368) | `ci` once the repo has `ci.yaml`, and `pr-title / pr-title` once the repo has its `pr-title` caller | `pr-title`, and `ci` once `loom` has `ci.yaml` (#91) |
| Required check `audit`, from `tunnel49-temple-audit` only | once that App exists | once that App exists |

Bypass list (issue #6, ADR 0007): the repository roles **Maintain** and **Admin**
(`RepositoryRole` ids 2 and 5) in bypass mode `pull_request`. Operators can't approve their own PRs, so this lets them land PRs they
authored; it allows merging a PR that doesn't meet the rules, but **never pushing to `main`
directly**. Sessions will open PRs as a machine user (#107) so the operator can approve them;
until it exists, the operator's own session PRs need this bypass, in loom too.

GitHub Actions is **not** on the list, although the operator asked for it on 2026-12-09: GitHub
rejects it on a repo ruleset ("Actor GitHub Actions integration must be part of the ruleset
source or owner organization", HTTP 422). merge doesn't need it, see below.

Notes:
- The merge agent merges with `GITHUB_TOKEN` and goes through the rules like any merge. It merges only
  when an operator's latest review approves the head commit and the latest `ci` on it passed
  (ADR 0005), which is exactly what the rules require. If a rule is ever added that merge
  can't meet, merge's merge fails and the operator merges by hand (bypass) instead.
- Without an Actions bypass, no workflow's `GITHUB_TOKEN` can merge a PR early either.
- Pinning `ci` to app id 15368 means only a check from GitHub Actions counts; a commit status
  named `ci` posted by another app or token does not.
- The check name must match the `ci` job's name in `loom-template`'s `ci.yaml`.
- 15368 is the GitHub Actions app on github.com, confirmed from `ci` check runs on
  `tunnel49/loom-e2e` (2026-12-09).

To check it: Repo → Settings → Rules → Rulesets → `loom-main`.

## Governance audit (Proposal #110)

Every PR to the default branch of a Loom repo needs a passing `audit` check from the
`tunnel49-temple-audit` App. No repo needs a caller or a key for it:

1. `audit-dispatch` in loom starts the audit for a loom PR as soon as its PR title check finishes
   (every push, title or description edit; a `workflow_run`, so it runs main's copy, #163). For
   the other repos it sweeps (every 5 minutes, which GitHub often delays): it lists the open PRs
   to main of every repo with the `loom` topic, and for each head commit with no `audit` check from the audit App starts
   `audit.yaml` in `tunnel49/temple` (`workflow_dispatch`, as `tunnel49-loom-audit-dispatch`,
   whose only permission is Actions write on temple).
2. temple's `audit.yaml` calls loom's reusable `audit.yaml`, which posts the `audit` check run on
   the PR's head commit as `tunnel49-temple-audit`, which trusts temple's `audit.yaml`.
   When the audit has findings it also posts one comment on the PR, edited in place on later
   audits (and edited to say so once a later audit has none); a clean PR gets no comment (#147).
3. repo-setup adds `audit`, pinned to that App's id, to the `loom-main` ruleset of each repo it
   sets up, once the App exists. A check or status named `audit` from anything else doesn't count.

v0 is a stub: it passes unless the PR description has a line `audit-stub: fail`. To audit a PR
again (after editing its description, or after a failed run): Actions → **Check · Request audits**
→ Run workflow, PR `loom-e2e#12`. GitHub's "Re-run" button on the check does nothing, because
the App has no webhook.

Setting it up, once:
1. Create `tunnel49/temple` (public) from `loom-template`: Setup · Create a repo, Repo name
   `temple`. Then merge temple's
   `audit.yaml` caller (the header of loom's `.github/workflows/audit.yaml`) and its `ci.yaml`.
2. Create **tunnel49-loom-audit-dispatch** as [An App that trusts a workflow](#an-app-that-trusts-a-workflow)
   says; install it on **temple only**.
3. Create **tunnel49-temple-audit** in the same way; install it on **All repositories**.
4. Run Setup · Repo settings for each repo (loom, loom-e2e, temple): the plan shows `audit` added to
   the required checks.

## Creating a product repo

1. Actions → "Setup · Create a repo" → Run workflow, Repo name = the new name. This creates the public
   repo from `loom-template` and applies settings, labels and the ruleset.
2. Edit `CLAUDE.md` (what the product is, stack, layout) and the README through a PR, e.g. from
   a Claude Code session on the new repo.
3. Write the first issue and add `loom:queued`.

A template copies files only. Settings, labels, rulesets, secrets and the collaborator-only PR
setting are not copied, which is why repo-setup runs straight after. Org secrets and variables apply to the
new repo automatically.

Every Loom repo is MIT-licensed, copyright tunnel49 (an org, not a person). repo-setup can't
add files, so its plan only notes a repo without a `LICENSE`; add loom's `LICENSE` in a PR.

### The `loom-template` template

`tunnel49/loom-template` (public; repo-setup with the **Template repository** box ticked turns on Settings → General → Template repository) contains:

- Caller workflows `implement.yaml`, `fix.yaml`, `chat.yaml`, `merge.yaml` (ADR 0004) and
  `pr-title.yaml` (ADR 0011; still to be added), each calling
  `tunnel49/loom/.github/workflows/<name>.yaml@main` with the `name:` and `permissions:` block
  from that workflow's header ([usage.md](usage.md#caller-workflows)). Callers pin `@main`.
- `ci.yaml`: Python 3.12 + `pytest -q`, job name `ci` (the ruleset's required check).
- A smoke test (pytest fails when it collects no tests), `CLAUDE.md` stub, `.gitignore`, README.
- `LICENSE`: MIT, copyright tunnel49, the same text as loom's.

For a different stack, change `ci.yaml` in the new repo and keep the job named `ci`.
