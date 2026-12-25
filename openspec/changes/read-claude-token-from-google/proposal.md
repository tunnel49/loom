## Why

The factory's secrets belong in Google Secret Manager
([weave/ADR-0012](https://github.com/tunnel49/weave/blob/main/docs/decisions/0012-secrets-in-google-secret-manager/adr.md)),
but the sandbox's act job still gets the Claude token from GitHub's organization secret `CLAUDE_CODE_OAUTH_TOKEN`. Every
repository of the organization has access to that one. The token's place in Google, the secret `claude-token`, is
declared, and only loom's act job on `main` may read it. Nothing reads it yet.

Task: [loom#507](https://github.com/tunnel49/loom/issues/507), part of
[loom#210](https://github.com/tunnel49/loom/issues/210).

## What Changes

- The act job reads the Claude token from Google Secret Manager, with the sign-in to Google Cloud that it already has,
  when the setting `CLAUDE_TOKEN_SECRET` names the secret there.
- When Google doesn't give the token, the job fails before the agent starts and shows Google's own message. It doesn't
  go on with the organization secret, since that would hide the failure.
- Without the setting, the job uses the organization secret as today, so the sandbox works at every step of the move.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `model-proxy`: adds "The act job reads the subscription token from Google" and "A token from Google is hidden in the
  log", and modifies "Claude Code in the agent's container reaches the model", for a job that has neither the setting nor
  the organization secret and for the line that hides the token.

## Impact

- `internal/act`, `docs/sandbox.md`, `docs/setup.md` and `docs/usage.md`. This change edits no workflow file.
- `CLAUDE_TOKEN_SECRET` is an environment variable of the act job. It holds the secret's full name,
  `projects/<project>/secrets/claude-token`, with no version, as `TEMPORAL_API_KEY_SECRET` does for `build.yaml`.
- `build.yaml` shows the call: `GET https://secretmanager.googleapis.com/v1/<full name>/versions/latest:access` with the
  job's `GOOGLE_TOKEN` as `Bearer`. The answer is `{"payload":{"data":"<the value in base64>"}}`, and a refusal is
  `{"error":{"code":403,"message":"…","status":"PERMISSION_DENIED"}}`, the same form as Cloud KMS's.
- The sign-in lasts five minutes, so the token is read before the images are pulled, near the calls to Cloud KMS.
- The call is made once and not repeated, as in `build.yaml`. When it fails, the agent has cost nothing yet.
- GitHub hides an organization secret in a job's log by itself, but not a value that the job fetched. The workflow command
  `::add-mask::<value>` makes it do so. GitHub shows that line itself with `***`, but a test that reads what the job
  prints finds the token in it, and nowhere else.
- The token stays in the memory of the job's process and is given to the model proxy as today. It is written to no file
  and is in no command's arguments or environment.

By hand, not in the task list, in this order:

1. Before the code is merged:
   - The token is pasted as a new version of `claude-token` in Google Cloud's console.
   - `CLAUDE_TOKEN_SECRET` goes in `settings.env` on the branch `environment`, and in that branch's README.
   - `CLAUDE_TOKEN_SECRET` goes in the list `names` in `.github/workflows/sandbox.yaml`. Without that it doesn't reach the
     job's program, which then uses the organization secret.
2. The code is merged, and the run of the step `trial` that this starts reads the token from Google. If it can't, taking the
   setting out of `settings.env` brings the organization secret back for the next run.
3. After such a run has succeeded, `CLAUDE_CODE_OAUTH_TOKEN` and its comment go out of `sandbox.yaml`. From then on a job
   without the setting fails and names it. The code that uses the organization secret has no use then, and is removed
   separately.

The organization secret itself stays for the older agents in `implement.yaml`, `fix.yaml` and `chat.yaml`. Until they are
gone the token is in two places, and a new one has to be put in both. Loom's decision 0003 says that it is stored
once, as an organization secret. weave/ADR-0012 has settled the move, so the two places hold only until the older agents
are gone. A new record then replaces 0003, in a pull request of its own.
