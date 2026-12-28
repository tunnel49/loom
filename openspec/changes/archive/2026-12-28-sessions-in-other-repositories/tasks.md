# Tasks

All scenarios are those that this Change adds to the spec `agent-sessions`.

## 1. The session in another repository

- [x] 1.1 Scenario "An issue in dialekt": the three calls are as the proposal's "GitHub's calls to sign in as the App" says, with values from the job's environment
- [x] 1.2 Scenario "An issue in dialekt", for a session of several parts, and for a job that is lost between two parts: the next job signs in itself, lists the artifacts with the App's token, and each part is there once
- [x] 1.3 Scenario "A build that outlasts a token"
- [x] 1.4 Scenario "An issue in loom"
- [x] 1.5 Scenario "No App in the settings"
- [x] 1.6 When the log of a run in loom-e2e has no session, GitHub isn't asked to sign the Flow in, and there is no warning

## 2. A sign-in that fails

- [x] 2.1 Scenario "The App isn't installed", and the same for a refusal of the identity token and of the App's token, each with GitHub's own message
- [x] 2.2 Scenario "GitHub throttles the sign-in", and the same for a 503 to each of the three calls. The new try begins with a new identity token
- [x] 2.3 A GitHub that says nothing during the sign-in is asked again, and Temporal doesn't take the job for lost
- [x] 2.4 When GitHub still fails the sign-in after 10 minutes, the Flow goes on, with a warning that has GitHub's last message
- [x] 2.5 Scenario "Nobody can read the tokens", for a session that is saved, a sign-in that is refused and an artifact that is refused

## 3. Documentation

- [x] 3.1 "The sessions on the issue" in `docs/factory-loop.md` says with which token a session is saved in loom and elsewhere, and when a sign-in that fails or a missing `SESSIONS_CLIENT_ID` leads to the warning, with the link to `openspec/specs/agent-sessions/spec.md` that it has
- [x] 3.2 "An App that trusts a workflow" in `docs/setup.md` names `SESSIONS_CLIENT_ID` as the setting for the client ID of `tunnel49-loom-sessions`
