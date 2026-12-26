## Why

The finalize job pushes a step's patch in one of two ways. With a token it signs in to GitHub, and without one it takes a
branch of code of its own, which pushes without signing in. In production there always is a token. Only the tests of
`internal/result` push without one, so they test a way that production never takes. And if the token were ever missing in
production, the job would still ask GitHub, and show what GitHub or git answers instead of what is missing.

The rule behind the change is that a test may use other values than production, such as a token of its own, but never so
that the code can tell the two apart. A missing value is an error, and never means "this is a test" or "this is production".
No branch in the code is there only for a test.

Task: [loom#794](https://github.com/tunnel49/loom/issues/794), part of
[loom#792](https://github.com/tunnel49/loom/issues/792). The rule is
[record 0026 in weave](https://github.com/tunnel49/weave/blob/main/docs/decisions/0026-the-core-has-no-configuration/adr.md).

## What Changes

- There is one way to push, and it always signs in with a token. The branch for an empty token in `internal/result` is gone.
- `finalize open-pull-request` without a token fails at its start and says that `GH_TOKEN` is missing. It asks nothing of
  GitHub.
- The push itself also refuses to go on without a token, before it calls git.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-result`: adds the requirement "A push always has a token".

## Impact

- `internal/result`, `internal/finalize` and their tests. With a token, the job does what it did.
- `finalize open-pull-request` checks the token once, before anything else, for every step that ends there, `fix` included.
- `finalize request-recording` and `finalize comment-findings` stay as they are. When the sign-in for the recording fails,
  `request-recording` runs without a token on purpose: GitHub refuses it, and that refusal is a warning and is handed on. So
  the check doesn't go into `internal/github`, which all three use.
- The tests of `internal/result` that push give a token of their own, any value that is no real one. They push to a folder,
  where git signs in to nothing. That the token reaches GitHub is shown by the tests of `internal/finalize`, whose stand-in
  for GitHub takes nothing without it.
- How the job reads its environment doesn't change, and there is no linter for the rule. Both are Tasks of their own.
- No workflow file changes, and no page in `docs/` becomes wrong.
