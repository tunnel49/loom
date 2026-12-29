## Why

The agent that builds a change also writes the tests of its own code, and a test can pass while it shows nothing: it checks
too little, or names a scenario and tries something else. The four reviewers of today are asked about the code. Three of them
are told to leave out test coverage, and all of them read the implementation beside the tests, which easily convinces a
reader that the tests are fine. So nobody asks whether the tests show what the change's scenarios say. A reviewer that gets the
scenarios and the tests, and not the code, has only the tests to go by. What it finds also shows how much it would add to have
the tests written by a separate agent that can't see the code. That is decided and not built.

Task: [loom#491](https://github.com/tunnel49/loom/issues/491), part of
[loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- A step `review-tests`. Its agent is told the change, finds the repository's tests and specs, and finds no other code. For
  each scenario it asks whether a test really shows it, and whether that test would fail if the behaviour were wrong.
- `change.diff` holds only what the commit changed in the files that the step's definition opens. Today it holds everything,
  whatever the step opens. The four reviewers of today open the whole repository, so theirs stays as it is.

### The step's definition

`config/sandbox/review-tests.yaml` has `result: findings`, the model `claude-opus-5-6` and the effort `high`, as `review` has.
It makes nothing writable and doesn't ask for the discussion. These are its readable patterns, and what each is for:

| Pattern | Opens |
|---|---|
| `/change.diff` | what the commit changed in the files below |
| `/FACTORY.md` | what the agent is told of the repository, such as how a test names its scenario |
| `/openspec/specs/` | the scenarios there are, and the glossary of those that run as tests |
| `*_test.go` | Go tests, in any folder |
| `testdata/` | their data, in any folder |
| `/internal/**/*test/` | packages that only tests use, such as `internal/prepare/githubtest`, loom's stand-in for GitHub |
| `/tests/` | the tests of the scripts, with their stand-ins |

It doesn't open `go.mod`, so no modules are downloaded for it. The change's own specs are added to its files as for every step.

Its instructions are, word for word:

> Review the tests of the change below before it is merged. For each scenario in the change's specs, answer two questions: does a test really show it, and would that test fail if the behaviour were wrong?
>
> A test can pass while it shows nothing. You get the tests without the code they test, so that the code can't convince you. That the code is missing is no finding. The tests can't run without it, so read them.
>
> change.diff, in the root of the repository, is what the commit changed in the files you have. Beside it are all the tests of the repository, with their data and stand-ins, and its specs, as they are right after the change. A test that the commit didn't change can show a scenario too, and a scenario can itself run as a test, through step definitions in a test file.
>
> Report each scenario that no test shows, and each test that would still pass if what its scenario says were wrong. Leave out style, naming, and anything that no scenario of the change asks for.
>
> Hand back at most 10 findings, the most serious first, with one problem in each:

The point of `review.yaml` on weight follows, word for word, and after it these two:

> - place: the file and line of the test, or of the scenario in its spec when there is no test
> - problem: the scenario by its name, the test by its name or that there is none, and what could be wrong without a test failing, in at most 60 words

### What the instructions have to achieve

These cases were chosen before the text. A person who changes the text later can hold it to them.

| The agent gets | It is to |
|---|---|
| a scenario that no test shows | report it, and say that there is no test |
| a test that names its scenario and would pass with the behaviour wrong | report it, with both names and what would go unnoticed |
| a scenario that a test really shows, also one that the commit didn't change | report nothing |
| a scenario that runs as a test through step definitions | look at those definitions, and not report that the test is missing |
| a test that calls code which isn't there | not report that the code is missing |

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `review-step`: adds "A reviewer reads the tests without the code" and "The tests' reviewer goes through the change's scenarios".
- `agent-sandbox`: adds "What a commit changed is shown only for the files a step opens".

## Impact

- `config/sandbox/review-tests.yaml`, `internal/prepare`, `docs/sandbox.md` and `docs/factory-loop.md`. No workflow file changes.
- A build and the flow `review` run every step whose definition has findings as its result, each in a run of its own and with a
  count of its own. So they run this one from the moment it is on `main`, and `build/` needs no new code.
- As with every reviewer, its `block` and `soon` findings become review threads that hold the merge until someone resolves them.
  A build takes some minutes longer.
- `TestReviewSpec` in `internal/act` runs the scenarios of `review-step`. Those added here are written in the sentences it already
  has, and run with it once it names this change. The scenarios of `agent-sandbox` don't run, and get tests that name them.
- The form of a finding stays as it is: a weight, a place and the problem. That the problem names the scenario and the test is
  asked of the agent, and nothing checks it.
- `config/sandbox/prompt-findings.md` stays as it is, since all reviewers share it.
- A build of an issue that names no change has no scenarios for this reviewer to go through.
- The patterns fit loom and Go. Only loom's and loom-e2e's changes are reviewed today. Tests of another kind would need a pattern
  more. A folder in `internal/` whose name ends in `test` is taken for one that only tests use.
- No model has tried the instructions yet, and the agent that builds this can't. After the merge a person starts the flow
  `review` on a commit whose tests are known, and holds what `review-tests` finds to the cases above.
