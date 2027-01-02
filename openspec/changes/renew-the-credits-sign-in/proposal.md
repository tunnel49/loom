## Why

The plan's monthly API credits can pay for a review, but only for ten minutes: Claude's token lasts twice as long as GitHub's token of
the job has left, and nothing renews it. Seen on 2027-01-02: four reviews ended with "401 OAuth access token has expired", each about ten
minutes after the sign-in, in the middle of the agent's work. Claude Code doesn't try again after that answer, so their findings were lost.
One in four reviews in loom takes longer than ten minutes, so all of loom's reviews stay on the subscription, which has a weekly limit.

Task: [loom#1260](https://github.com/tunnel49/loom/issues/1260), part of [loom#1255](https://github.com/tunnel49/loom/issues/1255).

## What Changes

- While the agent of a Step that started on the credits works, the act job signs in to Claude again before each token ends, and the model
  proxy goes on with the new token.
- When that fails, the subscription's token takes its place in time, and the Step goes on.
- The run page says which of the two happened.
- `cmd/api-credits`, which signs in first, also hands on when its token ends.

Nobody gets this yet: `.github/workflows/sandbox.yaml` has to hand the act job what it needs, and a person writes those lines later.

## Limits to hold to

- Nothing under `.github/` changes. With `sandbox.yaml` as it is, `CLAUDE_CODE_OAUTH_TOKEN` holds either the credits' token or the
  subscription's, and the act job isn't told which. It then works as it does now, and so does the notice of `cmd/api-credits`.
- Which Steps use the credits stays the workflow's choice. The act job doesn't ask which Step it runs.
- GitHub's runner acts on no command while the agent works, since the act job stops them. A notice printed then is only text, and
  `::add-mask::` would itself put the token in the public log. So the job prints no token, not even to mask it.
- At least 15 seconds lie between two sign-ins, also after one that worked, so that tokens that hardly last don't make the job ask without
  a pause.
- Credits that are used up in the middle of a Step aren't covered: the Step then fails as it does now.

## What to know when building it

- A token from GitHub can be exchanged only once. Claude's API refuses a second exchange (`jti_reused`), so each try needs a new one.
  `ACTIONS_ID_TOKEN_REQUEST_URL` answers for the whole job, as often as it is asked.
- The answer to an exchange has `expires_in`, the lifetime of Claude's token in seconds. It is never under 60.
- An error of Go's HTTP client names the address it couldn't reach, and the one where the job asks GitHub for a token must not be in the log.
- Envoy's image has no shell, and Envoy's user is an id that no account on the machine has. A file for it has to be readable by everyone,
  so only the folder that it lies in can keep others out, as with the folder of the proxy's socket.
- As far as known, and not tried with the pinned image: Envoy takes over a new secret while it runs, without breaking off requests, when
  the secret comes through its secret discovery service from a watched file that is replaced by a rename. It may miss a file that is written
  in place, or a rename when only the file is mounted and not its folder.
- The tests that need Podman and gVisor skip themselves in the sandbox of the agent that builds this, and run in ci. Such a task is done when
  its test is written and compiles, and the agent's report says that it hasn't run.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `model-proxy`
- `agent-sandbox`

## Impact

- `cmd/api-credits`, `internal/apicredits`, `internal/modelproxy`, `internal/act`, `docs/sandbox.md` and `docs/design.md`.
- The agent's report, which the pull request shows, names each variable that `sandbox.yaml` has to hand to the act job for this, and
  where its value comes from: the credits' token and when it ends, the subscription's token beside it, `ACTIONS_ID_TOKEN_REQUEST_URL`,
  `ACTIONS_ID_TOKEN_REQUEST_TOKEN`, `CLAUDE_FEDERATION_RULE`, `CLAUDE_ORGANIZATION` and `CLAUDE_WORKSPACE`. They also have to be in the
  workflow's list for `sudo --preserve-env`.
- The test in `internal/apicredits` that reads `sandbox.yaml` stays as it is. Whoever changes the workflow's lines changes it with them.
