# Tasks

Scenarios without a spec's name are those of `change-build`.

## 1. The reviewers run together

- [x] 1.1 Scenario "Two reviewers"
- [x] 1.2 Scenario "The second reviewer ends first"
- [x] 1.3 Scenario "The flow for a commit", and case: when both reviews fail, the flow fails once both have ended and names them in the order of their names
- [x] 1.4 Scenarios "A fix is reviewed" and "A review of the fix fails" (spec pull-request-fix)

## 2. Each keeps its own limits

- [x] 2.1 Scenario "One of two reviews fails", also when the first one is refused or takes too long
- [x] 2.2 Scenario "Claude's limit stops two reviews", and case: when it stops only one, the other goes on meanwhile and isn't started again
- [x] 2.3 Scenario "The build is cancelled during its review", with two reviews that run
- [x] 2.4 Scenario "The job is run again", when the job is lost while two reviews run: neither is started a second time

## 3. What is shown

- [x] 3.1 Scenarios "A build with several reviews" and "A build that runs its review"
- [x] 3.2 Scenario "A build with a review" (spec runs-in-grafana), with two reviews that end at the same moment: Grafana has each once, with its own numbers
- [x] 3.3 Scenario "While the build still runs" (spec runs-in-grafana), with two reviews: the one that has ended is in Grafana while the other still runs

## 4. The rest

- [x] 4.1 The other scenarios of the requirements that this change modifies, and those of `commit-review`, still hold
- [x] 4.2 `docs/factory-loop.md` says that the flows `build`, `review` and `fix` start their reviewers at once and end when the last has ended, that one that waits for Claude's limit doesn't hold up the others, and that Temporal's page names each one that isn't done
