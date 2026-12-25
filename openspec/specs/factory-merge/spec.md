# factory-merge Specification

## Purpose

Says which of the factory's pull requests are merged without a person's approval, and how.

## Requirements

### Requirement: The factory merges its own checked pull request
Started with the ID of a sandbox run, the merging workflow SHALL squash merge the pull request that the run
opened, as the App `tunnel49-loom-merge`, when every condition of this spec holds. When one doesn't, it SHALL
merge nothing, fail, and name on the run page the one that doesn't hold. It SHALL decide at once, without
waiting for a check. It SHALL run no code from the repository it merges in.

#### Scenario: Every condition holds
- **WHEN** the workflow is started with a run that opened a pull request in a factory repository, and every condition holds
- **THEN** the pull request is squash merged, and the run page links it

#### Scenario: Started twice for the same run
- **WHEN** the workflow is started with a run whose pull request it has already merged
- **THEN** it passes, says that the pull request is merged, and changes nothing

#### Scenario: GitHub refuses the merge
- **WHEN** every condition holds, and GitHub refuses the merge, such as for another required check that is red
- **THEN** the workflow fails, and the run page holds GitHub's own message

### Requirement: Only in the factory's repositories
The workflow SHALL merge only in a repository on the list of factory repositories on loom's `main`. The list
SHALL start empty.

#### Scenario: A repository that isn't on the list
- **WHEN** the run's pull request is in a repository that isn't on the list
- **THEN** nothing is merged, and the run page says that the repository isn't on the list

### Requirement: The pull request and its commit come from a sandbox run
The workflow SHALL take the pull request, its commit, the step and the issue from what the run handed on. The
run SHALL be one of `sandbox.yaml` on loom's `main`, started on request, that ended in success.

#### Scenario: A run of another workflow
- **WHEN** the ID is of a run of another workflow, or of `sandbox.yaml` on another branch than `main`
- **THEN** nothing is merged, and the run page says that it isn't a sandbox run on `main`

#### Scenario: A run that failed or hasn't ended
- **WHEN** the run is still going, or ended in anything but success
- **THEN** nothing is merged, and the run page says how the run stands

#### Scenario: A run that opened no pull request
- **WHEN** the run succeeded and handed on no pull request
- **THEN** nothing is merged, and the run page says that the run opened none

### Requirement: The pull request is still the one that finalize opened
The pull request SHALL be open, opened by the App `tunnel49-loom-finalize`, go to the repository's `main`, and
have as its latest commit the one the run handed on. The merge itself SHALL name that commit, so that a push
after the check makes it fail.

#### Scenario: Someone pushed to the branch
- **WHEN** the pull request's latest commit isn't the one the run handed on
- **THEN** nothing is merged, and the run page names both commits

#### Scenario: Someone pushes during the check
- **WHEN** another commit is pushed after the conditions were checked and before the merge
- **THEN** nothing is merged, and the run page holds GitHub's own message

#### Scenario: Opened by someone else
- **WHEN** the pull request was opened by anyone but `tunnel49-loom-finalize`
- **THEN** nothing is merged, and the run page says who opened it

#### Scenario: Another branch than main
- **WHEN** the pull request goes to another branch than the repository's `main`
- **THEN** nothing is merged, and the run page names that branch

#### Scenario: A closed pull request
- **WHEN** the pull request was closed without being merged
- **THEN** nothing is merged, and the run page says that it is closed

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

### Requirement: The change is within the step's policy and leaves the workflows alone
Every path the pull request adds, changes, deletes or renames SHALL be one that the step's definition on
loom's `main` allows a change to, and none SHALL be under `.github/`, whatever the definition allows.

#### Scenario: A file outside the step's policy
- **WHEN** the pull request changes a file that the step's definition doesn't allow
- **THEN** nothing is merged, and the run page names the file

#### Scenario: A file under .github
- **WHEN** the step's definition allows `.github/`, and the pull request changes a file there
- **THEN** nothing is merged, and the run page names the file and says that a person has to approve it

#### Scenario: More files than GitHub lists
- **WHEN** GitHub doesn't list every file that the pull request changes
- **THEN** nothing is merged, and the run page says that the change is too large to check

### Requirement: The repository's own ci passed on that commit
The latest run of the repository's workflow `ci.yaml` for a pull request on that commit SHALL have ended in
success.

#### Scenario: A red ci
- **WHEN** the latest run of `ci.yaml` on the commit failed
- **THEN** nothing is merged, and the run page links that run

#### Scenario: ci hasn't ended
- **WHEN** `ci.yaml` is still running on the commit, or never ran on it
- **THEN** nothing is merged, and the run page says so without waiting for it

#### Scenario: Another workflow's check named ci
- **WHEN** another workflow has posted a green check named `ci` on the commit, and `ci.yaml` failed on it
- **THEN** nothing is merged

### Requirement: The commit message on main is the workflow's own
Where the repository's `main` has no merge queue, the title on `main` SHALL be the message of the commit finalize pushed,
with the pull request's number after it. The text SHALL link the run and close the step's issue. Neither SHALL come from
the pull request's title or description. Where `main` has a merge queue, GitHub takes both from the pull request.

#### Scenario: An edited description
- **WHEN** `main` has no merge queue, and someone has changed the pull request's title, and its description to close another issue
- **THEN** the commit on `main` has the title finalize gave it, and its text closes the step's issue and names no other

### Requirement: The App signs in only for a merge that may happen
The workflow SHALL get the App's token only once every condition holds, for that one repository, and with the
right to write its contents alone.

#### Scenario: A refused merge
- **WHEN** a condition doesn't hold
- **THEN** the App is not signed in to

### Requirement: A proposal waits for a person
The workflow SHALL NOT merge a pull request that the step `propose` opened, whatever repository it is in.

#### Scenario: A run of the propose step
- **WHEN** the workflow is started with a run of the step `propose`, and every other condition holds
- **THEN** nothing is merged, and the run page says that a person has to approve a proposal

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

### Requirement: A decision record waits for a person
The workflow SHALL NOT merge a pull request that the step `record` opened, whatever repository it is in.

#### Scenario: A run of the record step
- **WHEN** the workflow is started with a run of the step `record`, and every other condition holds
- **THEN** nothing is merged, and the run page says that a person has to approve a decision
