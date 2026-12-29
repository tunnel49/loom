# Tasks

All scenarios are those of the spec `agent-sessions`.

## 1. The session on the issue

- [x] 1.1 Scenario "A step that succeeds", with a last line that begins with another key than `type`, and with lines of the model proxy between those of the session
- [x] 1.2 Scenario "A step that fails"
- [x] 1.3 Scenarios "A step that takes too long" and "A flow that is cancelled"
- [x] 1.4 Scenarios "A build with reviews" and "The other flows"
- [x] 1.5 Scenario "A step that runs again after Claude's limit"
- [x] 1.6 Scenario "A line that GitHub masked"

## 2. Long sessions

- [x] 2.1 Scenario "A session larger than one part", and one of exactly 1,000,000 bytes, which is one artifact without a part in its name
- [x] 2.2 Scenario "A character at the cut"
- [x] 2.3 Nothing of a session is in what Temporal keeps of the flow

## 3. Runs without a session

- [x] 3.1 Scenario "The job `act` never ran", both ways
- [x] 3.2 Scenario "The agent never started"

## 4. Trying again

- [x] 4.1 Scenario "GitHub throttles the writes"
- [x] 4.2 Scenarios "GitHub's answer is lost" and "The job is lost between two parts", also when the issue has more artifacts than one page of the list
- [x] 4.3 Scenario "The log comes late"

## 5. A session that can't be saved

- [x] 5.1 Scenario "GitHub refuses the artifact", and the same for 403, 404 and 410
- [x] 5.2 Scenario "A failed step whose session can't be saved", and the same for a flow that is cancelled
- [x] 5.3 Scenario "An issue in another repository"
- [x] 5.4 Scenario "The log can't be read"
- [x] 5.5 Scenario "A run that can't be stopped"
- [x] 5.6 Scenario "Saving takes a while"

## 6. Documentation

- [x] 6.1 `docs/factory-loop.md` says where the session of each run is, how its artifacts are named and put together again, and when there is a warning instead, with a link to `openspec/specs/agent-sessions/spec.md`
