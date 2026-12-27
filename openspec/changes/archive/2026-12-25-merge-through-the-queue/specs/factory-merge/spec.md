## ADDED Requirements

### Requirement: With a merge queue, the pull request goes in the queue
Where the repository's `main` has a merge queue and every condition of this spec holds, the workflow SHALL put the pull
request in the queue as the App `tunnel49-loom-merge`, naming the commit the run handed on, and SHALL NOT merge it
directly. It SHALL pass once GitHub says that the pull request is in the queue or merged, without waiting for the queue.
When GitHub refuses, or gives no answer within 5 minutes, it SHALL fail.

#### Scenario: Put in the queue
- **WHEN** every condition holds in a repository whose `main` has a merge queue, and GitHub takes the pull request into it
- **THEN** the workflow passes, and the run page links the pull request and says that it is in the queue, not that it is merged

#### Scenario: Already in the queue
- **WHEN** the workflow is started again for a run whose pull request is in the queue
- **THEN** it passes and says that the pull request is in the queue

#### Scenario: GitHub doesn't take it into the queue
- **WHEN** GitHub refuses the request, or takes it and then says that it failed
- **THEN** the workflow fails, and the run page holds GitHub's own message

#### Scenario: No answer
- **WHEN** GitHub still says after 5 minutes that the request is pending
- **THEN** the workflow fails, and the run page says that the pull request may still get in the queue

#### Scenario: The rules can't be read
- **WHEN** GitHub doesn't say which rules hold for the repository's `main`
- **THEN** nothing is merged or put in the queue, and the run page holds GitHub's own message

## MODIFIED Requirements

### Requirement: The commit sits directly on the latest main
The commit SHALL have exactly one parent. Where the repository's `main` has no merge queue, the parent SHALL be the latest
commit on `main`. Where it has one, the parent SHALL be a commit on `main`, since the queue tests the change on the latest.
The workflow SHALL NOT update a branch that is behind.

#### Scenario: Main has moved
- **WHEN** `main` has no merge queue, and has a commit that the pull request's commit doesn't sit on
- **THEN** nothing is merged, the branch is left as it is, and the run page says that `main` has moved

#### Scenario: Main has moved, and has a queue
- **WHEN** `main` has a merge queue, and has got commits since the one that the pull request's commit sits on
- **THEN** the pull request goes in the queue, and the branch is left as it is

#### Scenario: A commit on top of one that isn't on main
- **WHEN** the step was started on a commit that isn't on `main`, so that the pull request holds that one too
- **THEN** nothing is merged or put in the queue, and the run page names the parent that isn't on `main`, or isn't the latest there when `main` has no queue

#### Scenario: A commit with two parents
- **WHEN** the pull request's commit is a merge commit
- **THEN** nothing is merged, and the run page says that it has two parents

### Requirement: The commit message on main is the workflow's own
Where the repository's `main` has no merge queue, the title on `main` SHALL be the message of the commit finalize pushed,
with the pull request's number after it. The text SHALL link the run and close the step's issue. Neither SHALL come from
the pull request's title or description. Where `main` has a merge queue, GitHub takes both from the pull request.

#### Scenario: An edited description
- **WHEN** `main` has no merge queue, and someone has changed the pull request's title, and its description to close another issue
- **THEN** the commit on `main` has the title finalize gave it, and its text closes the step's issue and names no other
