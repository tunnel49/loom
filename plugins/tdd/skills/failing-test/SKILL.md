---
name: failing-test
description: Write exactly one failing test, the red step of TDD. Use when a workflow step asks for the next failing test from the test list.
---

# Failing test (red)

## Input
- The test list and its next item (or the item the workflow names).
- The command that runs the tests (from the workflow, else the repo's `CLAUDE.md`).

## Do
1. Take one item. Write one test for it, as small as it can be while still saying something
   new. Use the names and the interface you wish the code had; the test is where that design
   is decided.
2. Run it. It must fail, and for the expected reason: the assertion, or a name that does not
   exist yet. A syntax error or a broken fixture is not red; fix the test.
3. If it passes at once, the behaviour already exists. Keep the test only if it pins down
   something worth keeping, note it as "passed as written" on the list, and pick the next item.
4. Write no production code. Do not change other tests. New ideas go on the list, not into code.

## Output
- One new test, failing, and the test list with the item marked in progress.
- Commit with the subject `red: <test name>` unless the workflow gives one, so the cycle can
  be replayed from the history.
