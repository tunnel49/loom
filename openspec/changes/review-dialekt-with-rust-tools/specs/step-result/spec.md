## MODIFIED Requirements

### Requirement: A review's findings are a comment on the pull request
Once a review's findings have passed the check, each open pull request whose newest commit is the reviewed one SHALL get
one comment. It SHALL name the step, link its definition as the review ran with it and the review's run, and give the count
of each weight. It SHALL hold the place and text, in a code fence they can't close, of each `block` and `soon` finding that
got no thread. A comment or thread that isn't made SHALL NOT make the job fail.

#### Scenario: A review with findings
- **WHEN** the step `review` hands back one finding of each weight for the newest commit of the open pull request 42
- **THEN** pull request 42 gets one comment, which names `review`, links `config/sandbox/review.yaml` at the commit of loom that the review ran with, links the run, counts all three, says that two of them are threads, and holds the text of none

#### Scenario: A review in a sandbox
- **WHEN** the step `review` ran in the sandbox `rust`, and hands back its findings for the newest commit of an open pull request
- **THEN** the comment names `review`, and links `config/sandbox/review-rust.yaml` at the commit of loom that the review ran with

#### Scenario: A review that found nothing
- **WHEN** the review hands back an empty list
- **THEN** the pull request gets one comment, which says that `review` found nothing

#### Scenario: Two reviewers
- **WHEN** the steps `review` and `review-with-history` have each reviewed the pull request's newest commit
- **THEN** the pull request has a comment of each, which names that step

#### Scenario: A finding that tries to act
- **WHEN** a finding that got no thread holds ```` ``` ````, `Closes #1`, a user's name after an `@` and an image link in its place or text
- **THEN** all of it is shown as text inside the fence

#### Scenario: Long findings
- **WHEN** the findings that got no thread are longer than 16 KiB
- **THEN** the comment holds their beginning, cut after a whole character, and says that it was cut and where the rest is

#### Scenario: The pull request has moved on
- **WHEN** the reviewed commit is in no pull request, in a closed one, or in an open one that has a newer commit
- **THEN** no comment and no thread is made, the job succeeds, and the run page says that no open pull request has that commit as its newest

#### Scenario: GitHub refuses
- **WHEN** GitHub refuses to list the pull requests or to make the comment
- **THEN** the job succeeds, and the run page has the findings and a warning with GitHub's own message

#### Scenario: GitHub refuses a thread
- **WHEN** GitHub refuses every place for one finding's thread and takes the other findings' threads
- **THEN** the job succeeds, the comment holds that one finding's place and text, and the run page has a warning with GitHub's own message
