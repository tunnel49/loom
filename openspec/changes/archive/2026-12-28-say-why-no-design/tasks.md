# Tasks

Scenarios without a spec's name are those of `change-writing`.

## 1. The reason leaves the sandbox

- [x] 1.1 Scenario "The agent's reason is handed on" (spec `step-result`), which leaves `no-change` as one of the five that
  "Downloading a run's artifacts" names (spec `step-artifacts`)
- [x] 1.2 Scenarios "No reason to hand on", for both, and "Another step changes nothing" (spec `step-result`)
- [x] 1.3 Scenario "A patch that changes nothing" (spec `step-result`) still holds, with the message it has today

## 2. The comment on the issue

- [x] 2.1 Scenario "The agent says why", also when the flow `task` runs the step
- [x] 2.2 Scenario "The step breaks down", for each of the three
- [x] 2.3 Scenarios "The step can't be started" and "The reason can't be read"
- [x] 2.4 Scenarios "A design is written", "Cancelled while the step runs" and "An issue in another repository"
- [x] 2.5 Scenario "GitHub refuses the comment about the design"

## 3. Who is mentioned

- [x] 3.1 Scenarios "Started by hand" and "Started for someone"
- [x] 3.2 Scenario "Nobody to mention", for both
- [x] 3.3 Scenario "A reason that tries to act"

## 4. One comment for one try

- [x] 4.1 Scenarios "GitHub's reply is lost" and "Another job goes on with the flow"
- [x] 4.2 Scenario "A second try"
- [x] 4.3 The other scenarios of `change-writing`, and those of `active-tasks`, still hold

## 5. The discussion below it

- [x] 5.1 Scenario "The factory's reason for no design" (spec `agent-sandbox`)
- [x] 5.2 Scenario "What only looks like the factory's answer" (spec `agent-sandbox`), for both marks. The
  requirement's other scenarios still hold
- [x] 5.3 The scenarios that `issue-discussion` has today still hold: this comment starts no round and isn't taken for an answer

## 6. Going on from an answer

- [x] 6.1 Scenario "The person decides" (spec `issue-discussion`)
- [x] 6.2 Scenarios "There is a design by now", for both, and "Nobody has answered" (spec `issue-discussion`)
- [x] 6.3 Scenario "GitHub refuses to start the design" (spec `issue-discussion`)

## 7. Documentation

- [x] 7.1 `docs/factory-loop.md` says what the issue gets when the flow `propose` ends without a design, who is mentioned, and that
  an answer below it starts the design again. It no longer says that the reason is only in the log of the job `act`
- [x] 7.2 `docs/sandbox.md` says that the step `propose` hands on the agent's reason, names the artifact `no-change` among those
  that aren't encrypted, and names this comment among what a step with the discussion is told
