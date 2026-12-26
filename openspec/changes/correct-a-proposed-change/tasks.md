# Tasks

## 1. The step (specs correct-step and agent-sandbox)

- [ ] 1.1 Scenario "What the correct agent is asked", with the spec `correct-step` run by the spec runner
- [ ] 1.2 Scenario "Told to leave open what is open"
- [ ] 1.3 Scenario "What the correct agent can change"
- [ ] 1.4 Scenarios "A pull request with code" and "A commit of no proposal"
- [ ] 1.5 Cases of the same: an older commit of the proposal's pull request, one that is closed, one that a person opened, one for
  another issue, and no issue
- [ ] 1.6 Scenario "A Task that names no change", and the case of a change that the commit lacks
- [ ] 1.7 Scenarios "What is said on the pull request" and "Nothing to correct"
- [ ] 1.8 Cases of the same: a comment by someone without Write is left out and its writer named in the log, and a comment from
  before the newest commit is left out
- [ ] 1.9 The scenarios of `fix-step`, and those of "An issue can name the change to build", still hold for the other steps

## 2. Its result (spec step-result)

- [ ] 2.1 Scenario "A correction on a pull request"
- [ ] 2.2 Scenario "What a correction hands on"
- [ ] 2.3 Scenario "The proposal moved or was closed in the meantime", for each of the three
- [ ] 2.4 Scenario "Another change", for each of the three
- [ ] 2.5 The scenarios of "A step on an issue ends in a pull request", "Pushed only to the step's own branch" and "A fix goes to the
  pull request it fixes" still hold

## 3. The flow (spec change-correction)

- [ ] 3.1 Scenario "A proposal is corrected", also when it is started by the name `correct` as the form does
- [ ] 3.2 Scenario "Other pull requests are open", for each of the four
- [ ] 3.3 Scenarios "Nothing to correct" and "The agent changes nothing"
- [ ] 3.4 Scenarios "No open proposal", "Two open proposals" and "GitHub refuses the list"
- [ ] 3.5 Scenarios "The flow's job is run again" and "The flow is cancelled"
- [ ] 3.6 The flow `fix` still takes only pull requests of the step `implement`

## 4. Documentation

- [ ] 4.1 `docs/sandbox.md` has a section on the step beside the one on the step that proposes, which also says which comments aren't told and
  that the design's page isn't recorded again
- [ ] 4.2 `docs/factory-loop.md` says how a proposed change is corrected, what the flow does and how to start it
