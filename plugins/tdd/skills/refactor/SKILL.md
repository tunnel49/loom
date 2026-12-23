---
name: refactor
description: Improve the design of the code just made green without changing its behaviour, the refactor step of TDD. Use when a workflow step asks for a refactor after green.
---

# Refactor

## Input
- A green suite and the code changed in the last cycles.

## Do
1. Look for duplication, unclear names, long functions and hard-coded values that the
   tests have now made general. Remove them in small steps.
2. Run the suite after each step. It stays green throughout; undo a step that turns it red.
3. Change no behaviour: add no test and no feature. Tests may be tidied too, but not weakened.
4. If nothing needs changing, say so and change nothing. A skipped refactor is fine.

## Output
- The tidied code, the suite green.
- Commit with the subject `refactor: <what changed>` unless the workflow gives one, or no
  commit if nothing changed.
