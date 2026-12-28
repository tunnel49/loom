# agent-sessions Specification

## Purpose

Says how the session of every agent, all that it did in one run of a step, gets onto the issue that the step worked on, and
what happens when it can't.

## Requirements

### Requirement: Every run's session is saved on its issue
When a run of a step has ended, however it ended, the flow that started it SHALL save the agent's session as an artifact of
the type `generic` on the issue that the step worked on; for a review, that is the Task whose change it reviewed. The artifact
SHALL be named after the step and the run, such as `implement run 101`. It SHALL hold every line of the session that the log of
the run's job `act` has, in order and unchanged but for the time in front.

#### Scenario: A step that succeeds
- **WHEN** the run 101 of the step `implement` for issue 41 in loom succeeds, and the log of its job `act` has a session of three lines among other output
- **THEN** issue 41 has one new artifact, `implement run 101`, whose text is those three lines without their times

#### Scenario: A step that fails
- **WHEN** the run 101 of the step `implement` for issue 41 in loom fails because its agent reached the limit of turns
- **THEN** issue 41 has the artifact `implement run 101` with the session up to its last line, and the build fails as it would have

#### Scenario: A step that takes too long
- **WHEN** a step's run is stopped because it took longer than 2 hours
- **THEN** the issue has the session as far as the log has it, and the build fails and says that the step took too long

#### Scenario: A flow that is cancelled
- **WHEN** a build is cancelled while its step runs
- **THEN** the issue has the session of the run that was stopped as far as the log has it, and the build ends as cancelled

#### Scenario: A build with reviews
- **WHEN** a build of issue 41 in loom runs `implement` as run 101, then `review` as run 102 and `review-general` as run 103
- **THEN** issue 41 has the artifacts `implement run 101`, `review run 102` and `review-general run 103`, each with its own session

#### Scenario: The other flows
- **WHEN** the flow `review`, `propose`, `record`, `fix`, `task` or `discuss` has run a step for an issue in loom
- **THEN** that issue has the step's session

#### Scenario: A step that runs again after Claude's limit
- **WHEN** Claude's limit stops the run 101 of `implement`, and the build runs the step again as run 102
- **THEN** the issue has the artifacts `implement run 101` and `implement run 102`

#### Scenario: A line that GitHub masked
- **WHEN** a line of the session isn't valid JSON, since GitHub put `***` in it
- **THEN** the artifact has that line as the log has it

### Requirement: A session is saved whole
A session of more than 1,000,000 bytes SHALL be saved in several artifacts of at most that size each, with the part and the
number of parts at the end of the name. The texts of all parts, one directly after the other in the order of their numbers,
SHALL be the session. Each part SHALL hold whole characters.

#### Scenario: A session larger than one part
- **WHEN** the session of run 101 of `implement` has 1,400,000 bytes
- **THEN** the issue has `implement run 101 part 1 of 2` and `implement run 101 part 2 of 2`, and their texts put together are the session, byte for byte

#### Scenario: A character at the cut
- **WHEN** the first 1,000,000 bytes of a longer session end in the middle of an `é`
- **THEN** that `é` is whole in one of the parts, and the parts put together are the session, byte for byte

### Requirement: A run without a session saves nothing
When a run ended before its agent started, the flow SHALL save nothing and give no warning about a session.

#### Scenario: The job `act` never ran
- **WHEN** a step's run fails in its job `prepare`, or is cancelled before its job `act` gets a machine
- **THEN** the issue has no new artifact, and the run page has no warning about a session

#### Scenario: The agent never started
- **WHEN** the job `act` fails before it starts its agent, and its log has no line of a session
- **THEN** the issue has no new artifact, and the run page has no warning about a session

### Requirement: A session is saved once
When GitHub throttles the flow, fails or doesn't answer, the flow SHALL try again, for at most 10 minutes for each run, and not before the
delay that GitHub gives. When the job that runs the flow is lost, the next one SHALL go on with it. No artifact of a session SHALL
be on the issue twice.

#### Scenario: GitHub throttles the writes
- **WHEN** GitHub answers 429 with a delay of 60 seconds to the second of two parts, and takes it after that
- **THEN** that part isn't sent again within the 60 seconds, the issue has each part once, and the run page has no warning

#### Scenario: GitHub's answer is lost
- **WHEN** GitHub saves an artifact, but its answer is lost
- **THEN** the issue has that artifact once, and the run page has no warning

#### Scenario: The job is lost between two parts
- **WHEN** the flow's job is lost after the first of two parts is saved, and is run again
- **THEN** the issue has each part once

#### Scenario: The log comes late
- **WHEN** GitHub answers 404 the first time the flow asks for the log of a run that has just ended, and then gives it
- **THEN** the issue has the session, and the run page has no warning

### Requirement: A session that can't be saved is a warning
When a session or a part of it can't be saved, the run page of the flow SHALL have a warning that names the step and the issue,
links the step's run and has GitHub's own message, however the flow ends. Saving SHALL change neither how the step and the flow
end nor the times of the step that Grafana gets.

#### Scenario: GitHub refuses the artifact
- **WHEN** `implement` opens a pull request for issue 41 in loom, and GitHub answers 422 with "Validation Failed" when its session is saved
- **THEN** GitHub isn't asked to save it again, the build goes on with its reviews and succeeds, and its run page has a warning with that message and a link to the step's run

#### Scenario: A failed step whose session can't be saved
- **WHEN** a step fails, and GitHub refuses its session
- **THEN** the flow fails with the step's own reason, and its run page has that reason and the warning

#### Scenario: An issue in another repository
- **WHEN** a build of issue 41 in loom-e2e has run its step, and GitHub refuses the session with 403 and "Resource not accessible by integration"
- **THEN** the build ends as it would have, with a warning that has that message

#### Scenario: The log can't be read
- **WHEN** GitHub still doesn't give the log of the job `act` after 10 minutes
- **THEN** the flow goes on as it would have, with a warning that has GitHub's last message

#### Scenario: A run that can't be stopped
- **WHEN** a step's run is to be stopped and still hasn't ended when the flow gives up waiting for that
- **THEN** the flow fails as it would have, with a warning that the session isn't saved since the run hasn't ended

#### Scenario: Saving takes a while
- **WHEN** a step's run ends at 05:20, and its session is saved at 05:23
- **THEN** the step's span in Grafana ends at 05:20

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
