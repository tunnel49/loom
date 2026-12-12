---
name: test-list
description: Write or update the TDD test list for one task of a spec change. Use when a workflow step asks for the test list, before the first failing test or when new cases turn up.
---

# Test list

The test list is the plan for the inner TDD loop: the behaviours still to be shown by a test,
one line each. It is a working note, not a spec. It changes as the code teaches you things.

## Input
- The change's spec scenarios and the task you are on (the workflow names both).
- The current list, if there is one, and the code as it stands.

## Do
1. List the behaviours this task needs, in plain words, one per line: normal cases, edge
   cases, errors. Use the scenarios as the source; one scenario often needs several tests.
2. Order them so each step is small and the first ones are the simplest that move the work
   forward. Pick the next one by what teaches the most for the least code.
3. Mark done items as done; add new cases you found; strike ones that turned out not to matter.
4. Do not write any test or code in this step, and do not design the solution here.

## Output
- The list, in the file the workflow names (default `tests.md` in the change folder,
  `openspec/changes/<change>/tests.md`), with the next item marked.
- Commit it with the subject `test-list: <task>` unless the workflow gives one.
