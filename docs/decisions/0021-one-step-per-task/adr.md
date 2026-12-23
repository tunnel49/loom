# Provisional: one run builds one Task, in one implement step

**Decided:** a run takes one Task, which is one small OpenSpec change, and ends in one pull request. One
implement step builds all of it. This is a starting point to test. It replaces
[0019](../0019-one-step-per-scenario/adr.md).

**For your change**
- The Task alone sets how much the agent takes on and how much a person reviews. If it is too big to review in
  one go, split it into several Tasks, not into more steps.
- A separate agent writes the behaviour tests from the scenarios, without seeing the code. The implementing
  agent builds against them and may add unit tests.
- Don't tell the implementing agent to work test-first.
- One run at a time per repo. A run may use several sandboxes.

**Turned down**
- A step per scenario: scenarios don't always divide the code, and it leaves OpenSpec's task list unused.
- A step per item in the task list: the items order the work, and have no result of their own.
- Test-first inside the agent: no gain found, at several times the tokens.

**Look again when** our own comparisons ([#305](https://github.com/tunnel49/loom/issues/305)) favour another
split, or changes are hard to review.

**Evidence:** 2026-12-23. The ways to split weren't compared, because that takes runs of the factory first.
[Small trials and studies](evidence.md), with
[the sources](../../sources.md#splitting-the-work-and-testing-it-adrs-0018-and-0021).
