## Why

`openspec/specs/glossary.md` says what each sentence of our scenarios means, and code says what a scenario with that sentence
checks. That code, the sentence's definition, is in the tests of `internal/act`, where no other package can use it. So a spec
whose code is in another package, such as `step-result` or `factory-merge`, would have to bring definitions of its own, and
one sentence would mean two things. The definitions of the spec `spec-runner` are in a second place already. It is also why no
one but the agent that writes the code can write the definitions today: both are in the same folder.

Task: [loom#739](https://github.com/tunnel49/loom/issues/739), part of [loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

- All definitions are in one package, and every spec that runs as a test runs there, with all of them.
- A sentence with two definitions fails the run and is named.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `spec-runner`: adds the requirement "A sentence has one definition".

## New sentences

None.

## Impact

- Built after the change `keep-to-the-glossary`, whose check of the definitions stays as it is.
- A package of its own in `internal/` holds the definitions and the tests that run `propose-step`, `review-step` and
  `spec-runner`. `internal/specrun` stays the runner, with its unit tests, and knows no sentence.
- No other test runs a spec of `openspec/specs/`, and a test shows that. Without it, the next spec that is rewritten could
  bring definitions of its own again, and all its scenarios would pass.
- What the definitions use to run a step, such as the stand-ins for Podman, `gh` and Claude Code, is in the tests of
  `internal/act` and is used by other tests there. It moves to where both can use it, as `internal/prepare/githubtest` is,
  and isn't copied.
- The stand-in for the model proxy is the test program itself, started once more (`TestMain` in `internal/act`). The package
  with the definitions needs that too.
- The specs' tests keep naming the changes they name today. No scenario and no meaning of a sentence changes.
- ci's job `checks` runs the tests in files under `internal/` that import `internal/specrun`, with the agent's container
  required. So a test that runs a spec stays in such a file, and one that needs a container stays out of it.
- By hand after the build, since no agent can write there: `FACTORY.md` names the new package.
