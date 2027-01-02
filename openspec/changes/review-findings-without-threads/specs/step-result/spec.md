## ADDED Requirements

### Requirement: A reviewer can be asked for a comment alone
A definition whose result is findings SHALL be able to say `comment-only: true`. Its review SHALL start no thread, whatever a
finding weighs. Its comment SHALL also name the reviewed commit by its full ID, and hold the weight, place and text of every
finding, notes too, in a code fence they can't close. It SHALL NOT be cut at 16 KiB, but only where GitHub takes no longer one.

#### Scenario: Findings in a comment alone
- **WHEN** a reviewer whose definition says `comment-only: true` hands back one finding of each weight for the newest commit of the open pull request 42, which changes the lines they name
- **THEN** pull request 42 gets no thread and one comment, which names the reviewer, holds the commit's full ID, links its definition and the run, counts all three, and holds the weight, place and text of each

#### Scenario: Nothing found by a reviewer that only comments
- **WHEN** such a reviewer hands back an empty list
- **THEN** the pull request gets one comment, which says that the reviewer found nothing, holds the commit's full ID and links the run

#### Scenario: A finding in a comment alone that tries to act
- **WHEN** a `block` finding and a `note` of such a reviewer each hold ```` ``` ````, `Closes #1`, a user's name after an `@` and an image link in their place and text
- **THEN** all of it is shown as text inside the fence

#### Scenario: Many findings in a comment alone
- **WHEN** the findings of such a reviewer are 40,000 characters long together
- **THEN** its one comment holds all of them, and doesn't say that something was cut

#### Scenario: More findings than a comment can hold
- **WHEN** the findings of such a reviewer are 70,000 characters long together
- **THEN** its one comment has at most 65,536 characters in all, holds the beginning of the findings, cut after a whole character, and says that they were cut and that all of them are in the log of the run's job `act`

## MODIFIED Requirements

### Requirement: A finding to deal with is a thread
Unless its definition says `comment-only: true`, a review whose findings have passed the check SHALL give each open pull request
whose newest commit is the reviewed one a thread for each `block` or `soon` finding. It SHALL be on the line the finding
names. Where GitHub takes none there, it SHALL be on the file, and for a file the pull request doesn't change, on the first
it does. It SHALL name the reviewer and the weight, link the run, and hold the finding's place and text in a code fence.

#### Scenario: A finding on a changed line
- **WHEN** the step `review` hands back a `block` finding at `internal/tally/tally.go:12` for the newest commit of the open pull request 42, which changes that line
- **THEN** pull request 42 has a thread on line 12 of that file, which names `review` and `block`, links the run, and holds the finding's place and text

#### Scenario: A finding away from the change
- **WHEN** a `soon` finding names a line that GitHub takes no thread on, in a file that the pull request changes, or names that file and no line
- **THEN** the pull request has a thread on the whole file, with the finding's own place in its text

#### Scenario: A finding in another file
- **WHEN** a finding's place is a file that the pull request doesn't change, or is no path at all
- **THEN** the pull request has a thread on the first file it changes, with the finding's own place in its text

#### Scenario: A note
- **WHEN** a review hands back one `note` and nothing else
- **THEN** the pull request gets no thread

#### Scenario: A thread that tries to act
- **WHEN** a finding's place or text holds ```` ``` ````, `Closes #1`, a user's name after an `@` and an image link
- **THEN** all of it is shown as text inside the fence of its thread

#### Scenario: A long finding
- **WHEN** a finding is longer than 16 KiB
- **THEN** its thread holds its beginning, cut after a whole character, and says that it was cut and where the rest is
