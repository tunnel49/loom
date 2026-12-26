## Why

A step in the sandbox is three jobs: `prepare` packs the commit, `act` runs the agent, `finalize` checks its patch. Each has
its own tests, but no test runs all three on loom's own files. That first happens after a merge, when the step `trial` runs on
`main`. On 2026-12-23 it [failed there](https://github.com/tunnel49/loom/actions/runs/51210509988): `finalize` refused every
patch, since loom's commit IDs are longer than it expected. All tests had passed, and the fix came six hours later. The fault
needed neither Google nor Claude to show.

Task: [loom#823](https://github.com/tunnel49/loom/issues/823), part of [loom#638](https://github.com/tunnel49/loom/issues/638).

## What Changes

- `ci` runs `trial` from beginning to end on the pull request's own code, as an ordinary Go test.
- Claude and Google are the stand-ins that the tests already have. So it needs no secret and no sign-in.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `required-checks`: adds the requirement "The sandbox's trial runs in ci".

## Impact

- One new test, beside the tests of `internal/act` that run the agent's container. It is skipped where they are, such as in the
  agent's sandbox, and fails in ci instead of being skipped. No workflow file changes.
- The step is the one in `config/sandbox/trial.yaml`. The commit has the files of the checkout that the test runs in, in that
  repository's object format, which is SHA-256 in loom.
- The code gets no branch that is there only for this test. What differs from production is what is handed in: the addresses and
  the keys.
- The trial on `main` stays. It still is the first to show a fault in the sign-in to Google, in pulling the agent's image, in
  what the workflow files hand from job to job, and in what the real Claude answers.
- Before the pull request that builds this is ready, a developer puts the fault of 2026-12-23 back and sees the test fail.
