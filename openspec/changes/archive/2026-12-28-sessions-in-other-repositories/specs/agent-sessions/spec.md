## ADDED Requirements

### Requirement: Another repository's session is saved with the App's token
When a Step worked on an issue in another repository than loom and the job has a `SESSIONS_CLIENT_ID`, the Flow SHALL save
the session with a token of the App that has this client ID. It SHALL get that token after it has read the session, for that
one repository and with no permission but `issues: write`. For everything but that issue's artifacts, and for all issues in
loom, it SHALL use the job's own token.

#### Scenario: An issue in dialekt
- **WHEN** the run 101 of `implement` for issue 41 in dialekt succeeds, and the job has a `SESSIONS_CLIENT_ID`
- **THEN** issue 41 in dialekt has the artifact `implement run 101` with the whole session, saved with a token of the App that was asked for dialekt alone and for `issues: write` alone
- **AND** the run and its log were read with the job's own token, and the run page has no warning about a session

#### Scenario: A build that outlasts a token
- **WHEN** a build of issue 41 in loom-e2e runs `implement` as run 101 and then `review` as run 102, which ends more than an hour after run 101
- **THEN** the issue has the sessions of both runs, each saved with a token that was made after its run had ended

#### Scenario: An issue in loom
- **WHEN** a Step for issue 41 in loom has run, and the job has a `SESSIONS_CLIENT_ID`
- **THEN** its session is saved with the job's own token, and GitHub isn't asked to sign the Flow in as the App

#### Scenario: No App in the settings
- **WHEN** a Step for issue 41 in loom-e2e has run, and the job has no `SESSIONS_CLIENT_ID`
- **THEN** GitHub is asked to save the session with the job's own token, and its refusal is the warning on the run page

### Requirement: A sign-in that fails is a warning
When GitHub refuses to sign the Flow in as the App, the session SHALL NOT be saved, and its warning SHALL say that the sign-in
failed, with GitHub's own message. When GitHub throttles the sign-in, fails or doesn't answer, the Flow SHALL try again, as when
it saves and within the same 10 minutes. The job's log, the run page and what Temporal keeps SHALL NOT have the identity token
or the App's token in them.

#### Scenario: The App isn't installed
- **WHEN** a build of issue 41 in loom-e2e has run its Step, and GitHub answers 404 with "Not Found" when it is asked for the App's installation there
- **THEN** GitHub isn't asked again for that session, and the build ends as it would have
- **AND** its run page has one warning for that session, which names the Step and the issue, links the Step's run, and says that the sign-in failed and "Not Found"

#### Scenario: GitHub throttles the sign-in
- **WHEN** GitHub answers 429 with a delay of 60 seconds when it is asked for the App's token, and gives the token after that
- **THEN** it isn't asked again within the 60 seconds, the issue has the session once, and the run page has no warning

#### Scenario: Nobody can read the tokens
- **WHEN** a session in loom-e2e is saved, or GitHub refuses the sign-in or the artifact
- **THEN** neither the identity token nor the App's token is in the job's log, on the run page or in what Temporal keeps of the Flow

### Requirement: GitHub may not know a new token at once
When GitHub answers 401 to the App's token in the first 5 seconds after the token was made, the Flow SHALL try again. A 401 after
that SHALL be final, and so SHALL any 401 to the job's own token: the session isn't saved, and its warning has GitHub's own
message.

#### Scenario: A new token that GitHub doesn't know yet
- **WHEN** a session is saved on an issue in dialekt, and GitHub answers 401 to the App's token three times and then accepts it, within 5 seconds
- **THEN** the issue has the session once, and the run page has no warning

#### Scenario: A new token that GitHub keeps refusing
- **WHEN** GitHub still answers 401 with "Bad credentials" 5 seconds after the App's token was made
- **THEN** the session isn't saved, the build ends as it would have, and its run page has one warning, which says "Bad credentials"
