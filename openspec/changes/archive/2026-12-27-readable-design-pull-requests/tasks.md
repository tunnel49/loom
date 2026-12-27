# Tasks

## 1. What the agents are asked for (specs propose-step and record-step)

- [x] 1.1 Scenario "Told to say what changes and why", which the test of the spec `propose-step` runs with the change
  `readable-design-pull-requests` named, and the spec's other scenarios still pass
- [x] 1.2 Scenario "Told to say what is decided and why"
- [x] 1.3 `config/sandbox/propose.yaml` and `config/sandbox/record.yaml` end with the texts of the proposal, word for word

## 2. What the act job hands on (spec step-artifacts)

- [x] 2.1 Scenario "The texts for a pull request are handed on", also when Cloud KMS answers `401` from the moment the agent starts
- [x] 2.2 Case: the agent changed nothing and handed back its report alone. The job succeeds and hands on the report
- [x] 2.3 Scenario "What the agent is held to" (spec step-result), for both steps
- [x] 2.4 The steps `implement` and `fix` hand on what they did before, and their agents are asked for no title, What or Why

## 3. The pull request (spec step-result)

- [x] 3.1 Scenario "A Task gets a proposal"
- [x] 3.2 Scenario "An issue gets a record"
- [x] 3.3 Scenarios "A design's What and Why" and "A record's What and Why"
- [x] 3.4 Scenario "A title written as a sentence", and a title whose first word is `HTTP`
- [x] 3.5 Scenario "A text of several lines"
- [x] 3.6 Scenarios "The repo's check of a proposal" and "The repo's check of a record"
- [x] 3.7 Scenario "A title that is too long"
- [x] 3.8 Scenario "A title that names an issue or a person", for each of the titles, and with a character that nobody sees
  between the sign and the number
- [x] 3.9 Scenario "No text for the pull request", for each of the three texts and for all of them
- [x] 3.10 Scenario "Nothing was changed"
- [x] 3.11 Scenario "A What and a Why that try to act", for each of the two, with a character that nobody sees inside a reference too
- [x] 3.12 Scenario "A long issue title", and the pull requests of the step `implement` are as before

## 4. Documentation

- [x] 4.1 `docs/sandbox.md` is right about what the steps `propose` and `record` hand back and open, where a pull request's title, What
  and Why come from, which text of an agent gets into a description and a commit message and how it is kept from acting there, and
  what the act job encrypts and uploads
