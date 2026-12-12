---
name: make-it-pass
description: Make the one failing test pass with the least code, the green step of TDD. Use when a workflow step asks to make the current red test pass.
---

# Make it pass (green)

## Input
- The one failing test from the red step, and the command that runs the tests.

## Do
1. Write the least production code that makes that test pass. Hard-coding or a simple branch
   is fine if that is all the test asks for; the next tests will force the general version.
2. Do not edit any test. If the test looks wrong, stop and say why instead.
3. Run the whole suite. Everything must pass. If an older test breaks, fix the code, not the test.
4. Do not tidy up, rename or add things no test asks for. That is the refactor step, or a new
   item on the list.

## Output
- The code change, the suite green, and the item marked done on the test list.
- Commit with the subject `green: <test name>` unless the workflow gives one.
