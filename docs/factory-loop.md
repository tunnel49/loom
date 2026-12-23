# The factory loop

How a change goes from an issue to a merged pull request in the factory on Temporal
(theme [#204](https://github.com/tunnel49/loom/issues/204)). This page is the current picture. It
replaces the pipeline in [#145](https://github.com/tunnel49/loom/issues/145), which is kept as
history.

**Status:** being built, starting with a proof of concept
([#206](https://github.com/tunnel49/loom/issues/206)). Until it runs, Loom works as
[design.md](design.md) describes. Terms are in [glossary.md](glossary.md).

## The loop

```mermaid
flowchart TD
    issue(["Issue labelled loom:queued"]) --> scen["The change's scenarios, frozen"]
    scen --> tests["Write behaviour tests<br/>(agent that can't see the implementation)"]
    tests --> impl["Implement the change<br/>(agent builds against the tests)"]
    impl --> pr["One pull request"]
    pr --> ci["ci"]
    ci --> review{"Operator approves?"}
    review -- yes --> merged(["Merged, issue closed"])
```

1. **Queue.** An operator labels an issue `loom:queued`. That starts one Workflow Execution on
   Temporal, which keeps track of the change until it is done.
2. **Scenarios.** The change's OpenSpec scenarios are the scope. They are frozen before any test or
   code is written, and no later step can edit them.
3. **Behaviour tests.** An agent writes the behaviour tests from the frozen scenarios. It can read
   the specs and the existing tests, but not the implementation.
4. **Implement, in one step.** The step's scope is the whole change, so each Task has to be
   tightly bounded and small enough to review in one go. The agent builds against the behaviour
   tests and may add unit tests of its own. It is not told to work test-first. This is a starting
   point to test against other ways of splitting ([ADR 0021](decisions/0021-one-step-per-task/adr.md)).
5. **Pull request.** The run ends in one pull request for the whole change. ci runs on it.
6. **Merge.** Nothing merges without the operator's approval
   ([ADR 0005](decisions/0005-merge-approved-prs/adr.md)).

**One run is one change:** one Task, one small OpenSpec change, one pull request
([conventions.md](conventions.md#issues)).

**One run at a time per repo.** Only one flow works on a repo at any time; the next waits. A
flow may run several sandboxes at once, and handles that itself.

## Inside a step

Every agent step runs the same way, as separate GitHub Actions jobs on fresh machines:

| Job | What it does |
|---|---|
| prepare | Packs the commit's files and the step's definition for the next job |
| act | Runs the agent in a sandbox that opens only what the definition names, and hands back a patch |
| verify | Only when a check needs code run: applies the patch, runs the tests and reports facts |
| finalize | Checks the patch and the facts against the definition, then pushes. The workflow reads from GitHub that the run has ended |

### The work package
What an agent is told comes from the issue and the action, and nothing else
([ADR 0025](decisions/0025-work-package-from-the-issue/adr.md)). The action is the step's definition: its
instruction, and the paths it opens, read from loom's `main` when the run starts. The issue's part is one
document attached to it, which the agent gets word for word: the
[issue artifact](https://docs.github.com/en/rest/issues/artifacts) of type `generic` named `Work package`.
It can be read on the issue's page before the run.

```markdown
# Work package

## Goal
What should be different afterwards, and why.

## Scenarios
The approved scenarios of the change.

## Tasks
- [ ] The change's task list, from its `tasks.md`

## Limits
What the change leaves out, and what is already decided, written out in full.
```

- **A change without new behaviour,** such as a move, has `## Done when` instead of `## Scenarios`: outcomes
  that can be checked in the patch.
- **The structure is fixed:** these headings, in this order, and no others of the first two levels. Only the
  limits may be empty, and no task may be ticked. prepare checks it, and the run stops before the agent starts when something is wrong.
- **The run stops too** when the issue has no work package or several, or when someone without Write in loom
  wrote the newest version. The prepare job's log says which version the run works from.
- **The task list orders the work, and one run does all of it.** It holds only what the agent can do in its
  sandbox, and says what should be there, not how to go about it (`openspec/config.yaml`, the rules for tasks).
- **It is written with the API:** `gh api repos/<owner>/<repo>/issues/<number>/artifacts -f name='Work package'
  -F body=@package.md`, and changed with `-X PATCH` on `…/artifacts/<artifact number>`.
- **`FACTORY.md` is added beside the package,** because every run in the repo needs it.

### What comes out
The agent has no GitHub access and no credential. A patch that breaks a rule is rejected whole.
[sandbox.md](sandbox.md) has the design.

## The proof of concept

The first version is the smallest loop that runs: one implement step for one scenario, on
`loom-e2e`. It is built in this order:

1. **One step, without Temporal.** A plain GitHub Actions run takes a queued issue holding one
   scenario through prepare, act and finalize, which opens the pull request. The agent writes its
   own tests, and there is no verify job.
2. **Temporal in front of that same step.** A build, one Workflow Execution, runs the implement step on
   one issue: it starts the step's run, follows it through GitHub and stops it when it takes too long
   (`build/`, spec [change-build](../openspec/specs/change-build/spec.md)). Anyone with Write in loom starts it
   with the form of `build.yaml`, whose one job also runs the Worker until the build has ended and then shows
   what Temporal billed. Nothing else is added, and it comes before any second step.

The behaviour test step, and Tasks with several scenarios, come after that.

## Decisions behind it

| Decision | Where |
|---|---|
| Temporal Cloud, with the workflow in Go, and where its Worker runs | [ADR 0022](decisions/0022-temporal-runs-the-factory/adr.md) |
| Agents run on our own prompt, in Claude Code | [ADR 0016](decisions/0016-own-prompt-in-claude-code/adr.md) |
| Agent instructions start from a specification and principles | [ADR 0017](decisions/0017-instructions-from-a-specification/adr.md) |
| Prompts and ways to split the work are compared on real work, and no person picks | [ADR 0018](decisions/0018-compare-on-real-work/adr.md) |
| Established practices rather than a vendor, and code is cheap to rewrite | [ADR 0020](decisions/0020-established-practices-not-vendors/adr.md) |
| One run is one change, built in one implement step: a starting point to test | [ADR 0021](decisions/0021-one-step-per-task/adr.md) |
| A separate agent writes the behaviour tests, and agents aren't told to work test-first | [ADR 0021](decisions/0021-one-step-per-task/adr.md) |
| The first run may do without Temporal, which comes in right after it, minimally scoped | This page, 2026-12-22 |
| What an agent is told comes from the issue's work package and the action | [ADR 0025](decisions/0025-work-package-from-the-issue/adr.md) |
| One run at a time per repo: running several adds more pain than value for now | [ADR 0021](decisions/0021-one-step-per-task/adr.md) |

## Not decided yet

- **Does the run wait for a person to approve the scenarios?**
  [#315](https://github.com/tunnel49/loom/issues/315) proposes that it does;
  [#204](https://github.com/tunnel49/loom/issues/204) (D2) recommends that it doesn't, with the
  specs reviewed on the change's pull request.
- **Where the scenarios come from:** a step of the run, or a spec pull request before it
  ([#315](https://github.com/tunnel49/loom/issues/315)).
- **How the behaviour test step and the implement step build one pull request:** in the sandbox
  design each step pushes its own branch, which fits the proof of concept's single step.
- **What happens when a step fails:** how often it is retried, and when the issue becomes
  `loom:stuck`.
- **How big a Task should be,** now that it alone bounds the implement step. To be learned from the runs
  ([ADR 0021](decisions/0021-one-step-per-task/adr.md)).
- **Which steps follow the implement step,** such as a refactor or an agent review
  ([#169](https://github.com/tunnel49/loom/issues/169)).
