# Tasks

## 1. What the agent is asked for (spec implement-step)

- [ ] 1.1 Scenario "Told to say what changes and why"
- [ ] 1.2 `config/sandbox/implement.yaml` asks for the texts of a pull request, and its instructions end with the text of the proposal, word for word.
  What stood there before is as it was

## 2. What the act job hands on (specs step-artifacts and step-result)

- [ ] 2.1 Scenario "The texts for a pull request are handed on" for the Step `implement`, also when Cloud KMS answers `401` from the moment the agent starts
- [ ] 2.2 Case: the agent of `implement` changed nothing and handed back its report alone. The job succeeds and hands on the report
- [ ] 2.3 Scenario "What the agent is held to" for `implement`, whose tests still run by themselves after a turn that changes a file
- [ ] 2.4 The Step `fix` hands on what it did before, and its agent is asked for no title, What or Why
- [ ] 2.5 Neither prepare nor the act job hands on the reason of a proposal any more, and nothing is left in the code that only served it

## 3. The pull request (spec step-result)

- [ ] 3.1 Scenario "A build with a design"
- [ ] 3.2 Scenario "A build without a design"
- [ ] 3.3 Scenario "A build of a part of a change"
- [ ] 3.4 Scenario "A build's title written as a sentence", and a title whose first word is `HTTP`
- [ ] 3.5 Scenarios "A long issue title" and "The repo's check of the title and description", for a build with a design and one without
- [ ] 3.6 Scenarios "A title that is too long", "A title that names an issue or a person" and "A title that keeps ci from starting", for `implement`
- [ ] 3.7 Scenario "No text for the pull request" for `implement`, for each of the three texts and for all of them
- [ ] 3.8 Scenario "Nothing was changed" for `implement`
- [ ] 3.9 Scenario "A What and a Why that try to act" for `implement`, for each of the two: the last line still closes the Step's issue, and nothing else is closed or mentioned
- [ ] 3.10 Scenario "A text of several lines" for `implement`
- [ ] 3.11 Scenario "A fix's commit message", and a fix still leaves the pull request's title and description as they are
- [ ] 3.12 The pull requests of `propose` and `record` are as before

## 4. Documentation

- [ ] 4.1 `docs/sandbox.md` says where the title, the What and the Why of a build's pull request come from, and is right about what the Step `implement`
  hands back, when it opens nothing, which texts of an agent get into a description and a commit message, and what the jobs hand on
