# Tasks

Scenarios without a spec's name are those of `issue-discussion`.

## 1. When a round is due

- [x] 1.1 Scenario "A question gets an answer", also when it is started by the name `discuss` as the form does
- [x] 1.2 Scenario "Several comments in a row", also when the issue has more comments than GitHub gives in one answer
- [x] 1.3 Scenarios "A comment that came while the answer was written" and "The comment that an answer names is gone"
- [x] 1.4 Scenarios "Comments that start no round", for each of the four, and "What only looks like an answer", for both
- [x] 1.5 Scenarios "An issue that isn't active", for both, "Another type of issue", for both, and "Another repository"

## 2. What the issue gets

- [x] 2.1 Scenarios "The round starts" and "Nothing to say"
- [x] 2.2 Scenarios "All four parts" and "Only a question"
- [x] 2.3 Scenario "The step read more than the round began with"
- [x] 2.4 Scenario "An answer that tries to act", for each of the four parts

## 3. A round that fails

- [x] 3.1 Scenarios "The step fails" and "What the step hands back can't be read"
- [x] 3.2 Scenario "GitHub doesn't give the discussion", for each of the three
- [x] 3.3 Scenario "A start after a round that failed"
- [x] 3.4 Scenarios "GitHub refuses the comment" and "GitHub's answer is lost", the second for both comments
- [x] 3.5 Scenarios "The step takes too long", "The flow is cancelled" and "Claude's limit is used up"

## 4. Beside the other flows

- [x] 4.1 Scenarios "A build is open", "A build is started" and "Two discussions"
- [x] 4.2 Scenarios "Another comment while a round is open" and "The job is run again"
- [x] 4.3 Scenario "The next job is for a discussion" (spec change-build); that spec's other scenarios still hold
- [x] 4.4 Scenario "A round in Temporal and in Grafana"

## 5. Documentation

- [x] 5.1 `docs/factory-loop.md` says what the flow `discuss` does, how to start it and what the issue gets, links the spec
  `issue-discussion`, and no longer says that only one flow at a time works on a repository, that every flow holds the lock
  or that no flow runs the step `discuss`
