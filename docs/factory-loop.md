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
    tests --> impl["Implement one scenario<br/>(agent builds against its tests)"]
    impl -- "next scenario" --> impl
    impl -- "all scenarios done" --> pr["One pull request"]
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
4. **Implement, once per scenario.** Each step's whole scope is one scenario. The agent builds
   against that scenario's behaviour tests and may add unit tests of its own. It is not told to
   work test-first.
5. **Pull request.** The run ends in one pull request for the whole change. ci runs on it.
6. **Merge.** Nothing merges without the operator's approval
   ([ADR 0005](decisions/0005-merge-approved-prs.md)).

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
| finalize | Checks the patch and the facts against the definition, then pushes; the build reads the run's end from GitHub |

The agent has no GitHub access and no credential. A patch that breaks a rule is rejected whole.
[sandbox.md](sandbox.md) has the design.

## The proof of concept

The first version is the smallest loop that runs: one implement step for one scenario, on
`loom-e2e`. It is built in this order:

1. **One step, without Temporal.** A plain GitHub Actions run takes a queued issue holding one
   scenario through prepare, act and finalize, which opens the pull request. The agent writes its
   own tests, and there is no verify job.
2. **Temporal in front of that same step.** A build, a Workflow Execution, runs the implement step on
   one issue: it starts the step's run, follows it through GitHub and stops it when it takes too long
   (`build/`, spec [change-build](../openspec/specs/change-build/spec.md)). An operator starts it with
   the form of `build.yaml`, whose one job also runs the Worker until the build has ended. The Worker
   moves out of Actions when a build first waits longer than a job can (6 hours), such as for a review.
   Nothing else is added, and it comes before any second step.

The behaviour test step, and one implement step per scenario, come after that.

## Decisions behind it

| Decision | Where |
|---|---|
| Temporal Cloud, with the workflow in Go | [#145](https://github.com/tunnel49/loom/issues/145) |
| Agents run on our own prompt, in Claude Code | [ADR 0016](decisions/0016-own-prompt-in-claude-code.md) |
| Agent instructions start from a specification and principles | [ADR 0017](decisions/0017-instructions-from-a-specification.md) |
| Prompts and ways to split the work are compared on real work, and no person picks | [ADR 0018](decisions/0018-compare-on-real-work.md) |
| Established practices rather than a vendor, and code is cheap to rewrite | [ADR 0020](decisions/0020-established-practices-not-vendors.md) |
| One run is one change, with one implement step per scenario | [ADR 0019](decisions/0019-one-step-per-scenario.md) |
| A separate agent writes the behaviour tests, and agents aren't told to work test-first | [ADR 0019](decisions/0019-one-step-per-scenario.md) |
| The first run may do without Temporal, which comes in right after it, minimally scoped | This page, 2026-12-22 |
| One run at a time per repo: running several adds more pain than value for now | [ADR 0019](decisions/0019-one-step-per-scenario.md) |

## Not decided yet

- **Does the run wait for a person to approve the scenarios?**
  [#315](https://github.com/tunnel49/loom/issues/315) proposes that it does;
  [#204](https://github.com/tunnel49/loom/issues/204) (D2) recommends that it doesn't, with the
  specs reviewed on the change's pull request.
- **Where the scenarios come from:** a step of the run, or a spec pull request before it
  ([#315](https://github.com/tunnel49/loom/issues/315)).
- **How several steps build one pull request:** in the sandbox design each step pushes its own
  branch, which fits the proof of concept's single step.
- **What happens when a step fails:** how often it is retried, and when the issue becomes
  `loom:stuck`.
- **Which steps follow the last scenario,** such as a refactor or an agent review
  ([#169](https://github.com/tunnel49/loom/issues/169)).
