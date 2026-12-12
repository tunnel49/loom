---
name: behaviour-tests
description: Write the behaviour tests for a spec change from its scenarios, before any implementation. Use when a workflow step asks for behaviour or acceptance tests for a change.
---

# Behaviour tests

These tests show that the change does what its spec says, as seen from outside. They are
written before the implementation, by a worker that does not read it, and the workflow freezes
them: the implementer may not edit them.

## Input
- The change's spec: its requirements and scenarios (`openspec/changes/<change>/specs/`).
- The repo's test setup: how tests are written and run (`CLAUDE.md`, `openspec/config.yaml`,
  existing tests). Read the public interfaces you test against; do not read how they are built.

## Do
1. Write at least one test per scenario. Name each test so it traces to its scenario; follow
   the repo's rule for that if it has one.
2. Test observable outcomes only: inputs, outputs, files, exit codes, calls at the boundary.
   No assertions on private functions or internal structure.
3. Write only test code and the fixtures it needs. Where the code under test does not exist
   yet, call it the way the spec describes; a missing function is a valid failure.
4. Run the tests. Each one must fail, and fail because the behaviour is missing (an assertion
   or a missing name), not because the test itself is broken. Fix any test that fails for the
   wrong reason or passes.

## Output
- The tests, and a short list of scenario to test names.
- Commit with the subject `behaviour-tests: <change>` unless the workflow gives one.
- If a scenario cannot be tested as written, say so and stop. Do not change the spec.
