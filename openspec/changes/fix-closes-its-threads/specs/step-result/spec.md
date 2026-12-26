## ADDED Requirements

### Requirement: A fix's answers go in the threads
Once the step `fix` has pushed its commit, the finalize job SHALL write each of its agent's answers in the thread it is for.
An answer SHALL say whether the thread is fixed or for a person, link the commit and the run, and hold the agent's words in a
code fence they can't close, cut after 16 KiB. An answer that can't be written, or a thread that can't be resolved, SHALL NOT
make the job fail.

#### Scenario: A fixed thread
- **WHEN** the step `fix` has pushed a commit to pull request 8, and its agent says of a reviewer's open thread that it is fixed
- **THEN** the thread has an answer with the agent's words and a link to that commit, and is resolved

#### Scenario: A thread for a person
- **WHEN** the agent says of a reviewer's open thread that it is for a person, and why
- **THEN** the thread has an answer that says so with the agent's reason, and stays open

#### Scenario: A thread without an answer
- **WHEN** the agent answers one of two open threads
- **THEN** the other gets no answer and stays open, and the run page has a warning that links it

#### Scenario: An answer that tries to act
- **WHEN** an answer holds ```` ``` ````, `Closes #1`, a user's name after an `@` and an image link
- **THEN** all of it is shown as text inside the fence

#### Scenario: Nothing is pushed
- **WHEN** the patch is rejected or changes nothing, or the pull request has moved or is closed
- **THEN** no thread gets an answer and none is resolved

#### Scenario: GitHub refuses an answer
- **WHEN** GitHub refuses the answer in one thread and takes the one in another, and both are fixed
- **THEN** the first stays open, the second is resolved, the job succeeds, and the run page has a warning with GitHub's own message

### Requirement: Only a fixed thread of the factory's is resolved
The finalize job SHALL answer only in open threads on the pull request it pushed to that the factory's own App started. It SHALL
resolve one only when the agent says that it is fixed and nobody but the App has written in it.

#### Scenario: A thread that a person wrote in
- **WHEN** a person has written in a reviewer's thread, and the agent says that it is fixed
- **THEN** the thread gets the answer and stays open

#### Scenario: Not a thread of the reviewers
- **WHEN** the agent hands back an answer for a thread that a person started, for a resolved one, and for an ID that is no thread on the pull request
- **THEN** none of them is answered or resolved, the job succeeds, and the run page has a warning that names each
