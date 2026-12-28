## Why

Each time a Step has run, its Flow saves the agent's session on the issue that the Step worked on. That works for issues in loom
only. When the factory works on an issue in another repository, such as [dialekt](https://github.com/tunnel49/dialekt) or
[loom-e2e](https://github.com/tunnel49/loom-e2e), GitHub refuses the session, since the job's token can write to issues in loom
only. The run then ends with a warning, and the session is lost once GitHub deletes the log. So what we learn from sessions
comes from loom alone.

Task: [loom#897](https://github.com/tunnel49/loom/issues/897), part of
[loom#209](https://github.com/tunnel49/loom/issues/209).

## What Changes

- For an issue in another repository than loom, the Flow signs in to GitHub as the App `tunnel49-loom-sessions` right before it
  saves the session, and saves it with the App's token.
- When GitHub refuses the sign-in, the run page has the warning that a session which can't be saved gets already, with GitHub's
  message. The Flow goes on.
- Issues in loom are saved as today.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sessions`: adds "Another repository's session is saved with the App's token" and "A sign-in that fails is a warning". Its
  other requirements stay as they are and hold for every repository.

## Limits to hold to

- The client ID comes from the job's environment as `SESSIONS_CLIENT_ID`. GitHub sets `ACTIONS_ID_TOKEN_REQUEST_URL` and
  `ACTIONS_ID_TOKEN_REQUEST_TOKEN` there too, since the job has `id-token: write`. The workflow file stays as it is.
- The App's token lasts one hour, and a Flow often takes longer. So the Activity "Save the session" makes a token of its own each time,
  after it has read the session from the log. When the log has no session, it doesn't sign in.
- Only the calls to `/repos/tunnel49/<other repository>/issues/<n>/artifacts` use the App's token, both to save and to list. The calls
  that read the run and its log use `GH_TOKEN`, as today, and so does everything for issues in loom.
- Without a `SESSIONS_CLIENT_ID`, the Flow asks with `GH_TOKEN` in every repository, as today. GitHub then refuses an issue
  elsewhere, and that is today's warning. When there is one and the sign-in fails, `GH_TOKEN` isn't tried instead.
- What is tried again when a session is saved is tried again in the sign-in too: 429, any 5xx and an answer that doesn't come.
  Every other refusal is final, also a 404. The 10 minutes for each run cover reading the log, signing in and saving together.
- A new try at the sign-in begins with its first call, so that it never uses an identity token that ran out while the Flow waited.
- The Activity's heartbeat may stay out for 2 minutes at most, and GitHub may take a minute for one answer. So three slow calls in a
  row must not make Temporal take the job for lost.
- The job's log and the run page are public. The identity token, the App's token and `ACTIONS_ID_TOKEN_REQUEST_TOKEN` are never
  printed, put in a warning or an error, or given to Temporal.

## GitHub's calls to sign in as the App

They were read in the source of
[create-github-app-token v3.5.0](https://github.com/actions/create-github-app-token/blob/acaece7d8da19e4b5d04e168913c70a76932682e/lib/create-oidc-auth.js),
and not tried from Go yet.

1. **The job's identity token:** `GET` on the address in `ACTIONS_ID_TOKEN_REQUEST_URL` with
   `&audience=https%3A%2F%2Fgithub.com%2Flogin%2Foauth` behind it, and
   `Authorization: Bearer <ACTIONS_ID_TOKEN_REQUEST_TOKEN>`. That address holds a `?` already, and isn't under the address of
   GitHub's API. The answer is `{"value": "<identity token>"}`.
2. **The App's installation:** `GET /repos/tunnel49/<repository>/installation?client_id=<client ID>` with
   `Authorization: Bearer <identity token>`. The answer has `id`, a number.
3. **The App's token:** `POST /app/installations/<id>/access_tokens?client_id=<client ID>` with the same header and the body
   `{"repositories": ["<repository>"], "permissions": {"issues": "write"}}`. The answer has `token` and `expires_at`.

Calls 2 and 3 go to GitHub's API.

## Impact

- `build/`, `docs/factory-loop.md` and `docs/setup.md`. The standard library is enough.
- No Activity is added, so a Flow that is open when this is merged goes on, and Temporal bills no more Activities than today.
- **By a person, before or after the merge:** the App is created from `apps/sessions.json`, trusts `build.yaml` on `main`, and is installed
  on all repositories, as `docs/setup.md` says. Its client ID is in `settings.env` on the branch `environment` as
  `SESSIONS_CLIENT_ID`. Until then, nothing changes.
- **By a person, once both are done:** start a Flow for an issue in loom-e2e or dialekt. The Task is achieved when the issue has the
  session of each Step.
- Any job of `build.yaml` on `main` can write to issues in all our repositories through the App. That file runs no agent, and its comment
  says that it never may.
- No new decision record. The Task decides on an App of its own, and that follows the records there are: an App has only the permissions
  that its workflow needs ([0006](../../../docs/decisions/0006-privileged-operator-flows/adr.md)), and preferably no stored key
  ([0009](../../../docs/decisions/0009-apps-from-manifests/adr.md)). Nobody approves each run, as with the other Apps that trust a workflow.
- Not in it: sessions of runs from before this Change.
