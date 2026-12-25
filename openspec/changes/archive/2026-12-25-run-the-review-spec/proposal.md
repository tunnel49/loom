## Why

The scenarios of `review-step` are prose. Tests name them in a comment, and nothing checks that a test does what its
scenario says. All code is to be rewritten from its specs, and a rewrite can only be checked against a spec that runs.
The reviews will change soon: more reviewers are planned, each with a definition of its own.

Task: [loom#603](https://github.com/tunnel49/loom/issues/603), part of
[loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

- Six of the seven scenarios of `review-step` are written as steps that the spec runner runs. They keep their names, and
  the requirements keep their text.
- "The agent answers in another form" stays prose. The real Claude Code refuses such an answer, and no stand-in can show
  that. `openspec/specs/review-step/old-scenarios.md` lists it, so the runner passes it over.
- The step works as before. Only tests change.

| Scenario | Rewritten |
|---|---|
| What the review agent finds | The same, with the files named |
| A commit with nothing before it | The same, and it says which of git's messages |
| The review's model | The same, and it also says which question the agent is told |
| Another step's model | The same, with a definition that names no model |
| A review that finds something | The same, with the finding |
| No findings handed back | The same, and it says what the step's log tells |

Nothing that the old scenarios say is dropped.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `review-step`: rewrites the scenarios of its three requirements.

## Impact

- The tests in `internal/act`. They use the step definitions that the change `run-the-propose-spec` brings, so that one is
  built first. `openspec/specs/glossary.md` says what each sentence means.
- `runStep` fails the test when the prepare job fails. "A commit with nothing before it" is about that failure, so the
  definitions need its log and what it left to upload.
- `runStep` sets `TMPDIR` to a new folder inside the last one. All scenarios of a spec run in one test, so the folders
  nest, and at about the sixth run the model proxy's socket gets a longer path than the system allows. Each run has to
  start from the first `TMPDIR`.
- `TestReview`, `TestAnotherStepsModel`, `TestNoFindingsHandedBack` and `TestCommitWithNothingBeforeIt` show the same
  scenarios. `TestReview` also shows a scenario of `agent-sandbox`, so that part of it stays. The other three go.
  `TestReviewInItsContainer` stays.
