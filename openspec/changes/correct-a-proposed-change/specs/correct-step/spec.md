## Purpose

Says what the agent of the step `correct` is asked for when a proposed change has to be different, which pull request it works
on, what it is told, and what it can see and change.

## ADDED Requirements

### Requirement: The correct step puts what was agreed into the proposed change
The correct step's agent SHALL be asked to correct the OpenSpec change that its Task names by what is said about it on its pull
request, and to write what was agreed into the change itself, with its reason, since the agent that builds the change reads
nothing else. It SHALL run on Opus 5.6.

#### Scenario: What the correct agent is asked
- **GIVEN** the issue names the change `count-words`
- **AND** the commit holds only the files:
  ```text
  openspec/changes/count-words/proposal.md
  openspec/changes/count-words/specs/words/spec.md
  openspec/changes/count-words/tasks.md
  ```
- **AND** the commit is the newest of the pull request that the step `propose` opened
- **AND** someone with Write commented `Count empty lines too, as wc does.` on the pull request
- **WHEN** the step `correct` runs for the issue
- **THEN** the agent is told `Correct it by what is said about it after the change`
- **AND** the agent is told `write what was agreed into them, with its reason in the proposal`
- **AND** the agent runs on the model `claude-opus-5-6`

### Requirement: The correct step leaves open what is open
The correct step's agent SHALL be asked to leave alone, and to report, what people haven't agreed on and what takes another
Task or a decision that nobody has made. When that is all there is, it SHALL be asked to write nothing.

#### Scenario: Told to leave open what is open
- **GIVEN** the issue names the change `count-words`
- **AND** the commit holds only the files:
  ```text
  openspec/changes/count-words/proposal.md
  openspec/changes/count-words/specs/words/spec.md
  openspec/changes/count-words/tasks.md
  ```
- **AND** the commit is the newest of the pull request that the step `propose` opened
- **AND** someone with Write commented `Should it count empty lines?` on the pull request
- **WHEN** the step `correct` runs for the issue
- **THEN** the agent is told `Leave alone what people haven't agreed on yet`
- **AND** the agent is told `Write nothing if that is all there is`

### Requirement: The correct step works on a proposal's pull request
The correct step SHALL work only on the newest commit of an open pull request to `main` that finalize opened for the step's
issue from a branch of the step `propose`. For any other commit, with no issue, and when the issue names no change or one that
the commit lacks, the run SHALL stop before the agent starts.

#### Scenario: A pull request with code
- **GIVEN** the issue names the change `count-words`
- **AND** the commit holds only the files:
  ```text
  openspec/changes/count-words/proposal.md
  openspec/changes/count-words/specs/words/spec.md
  openspec/changes/count-words/tasks.md
  ```
- **AND** the commit is the newest of the pull request that the step `implement` opened
- **AND** someone with Write commented `Count empty lines too, as wc does.` on the pull request
- **WHEN** the step `correct` runs for the issue
- **THEN** the step fails, hands back nothing and says `no open pull request of the factory's`

#### Scenario: A commit of no proposal
- **GIVEN** the issue names the change `count-words`
- **AND** the commit holds only the files:
  ```text
  openspec/changes/count-words/proposal.md
  openspec/changes/count-words/specs/words/spec.md
  openspec/changes/count-words/tasks.md
  ```
- **WHEN** the step `correct` runs for the issue
- **THEN** the step fails, hands back nothing and says `no open pull request of the factory's`

#### Scenario: A Task that names no change
- **GIVEN** the commit is the newest of the pull request that the step `propose` opened
- **AND** someone with Write commented `Count empty lines too, as wc does.` on the pull request
- **WHEN** the step `correct` runs for the issue
- **THEN** the step fails, hands back nothing and says `which is no change's name`

### Requirement: The correct step is told what is said on the pull request
After the change's proposal, specs and task list, the correct step's agent SHALL get of its pull request what the step `fix`
gets of its own, by the same rules: the open threads of the factory's reviewers, what people with Write in loom last wrote
after the newest commit, and the checks that failed. When there is none of these, the run SHALL stop before the agent starts.

#### Scenario: What is said on the pull request
- **GIVEN** the issue names the change `count-words`
- **AND** the commit holds only the files:
  ```text
  openspec/changes/count-words/proposal.md
  openspec/changes/count-words/specs/words/spec.md
  openspec/changes/count-words/tasks.md
  ```
- **AND** the commit is the newest of the pull request that the step `propose` opened
- **AND** someone with Write commented `Count empty lines too, as wc does.` on the pull request
- **WHEN** the step `correct` runs for the issue
- **THEN** the agent is told `openspec/changes/count-words/proposal.md`
- **AND** the agent is told `openspec/changes/count-words/specs/words/spec.md`
- **AND** the agent is told `openspec/changes/count-words/tasks.md`
- **AND** the agent is told `Count empty lines too, as wc does.`

#### Scenario: Nothing to correct
- **GIVEN** the issue names the change `count-words`
- **AND** the commit holds only the files:
  ```text
  openspec/changes/count-words/proposal.md
  openspec/changes/count-words/specs/words/spec.md
  openspec/changes/count-words/tasks.md
  ```
- **AND** the commit is the newest of the pull request that the step `propose` opened
- **WHEN** the step `correct` runs for the issue
- **THEN** the step fails, hands back nothing and says `says what to correct`

### Requirement: The correct step opens the whole repository and only changes for writing
The correct step's agent SHALL be able to read every file of the repository. It SHALL be able to change what is under
`openspec/changes/` and nothing else, and the step's policy SHALL allow no other change.

#### Scenario: What the correct agent can change
- **GIVEN** the issue names the change `count-words`
- **AND** the commit holds only the files:
  ```text
  docs/decisions/0001-greet/adr.md
  internal/greet/greet.go
  openspec/changes/count-words/design.md
  openspec/changes/count-words/proposal.md
  openspec/changes/count-words/specs/words/spec.md
  openspec/changes/count-words/tasks.md
  openspec/specs/greet/spec.md
  ```
- **AND** the commit is the newest of the pull request that the step `propose` opened
- **AND** someone with Write commented `Count empty lines too, as wc does.` on the pull request
- **AND** the agent will try to write the files:
  ```text
  docs/decisions/0001-greet/adr.md
  internal/greet/greet.go
  openspec/changes/count-words/design.md
  openspec/changes/count-words/proposal.md
  openspec/changes/count-words/specs/lines/spec.md
  openspec/specs/greet/spec.md
  ```
- **WHEN** the step `correct` runs for the issue
- **THEN** the agent finds these files and no others:
  ```text
  docs/decisions/0001-greet/adr.md
  internal/greet/greet.go
  openspec/changes/count-words/design.md
  openspec/changes/count-words/proposal.md
  openspec/changes/count-words/specs/words/spec.md
  openspec/changes/count-words/tasks.md
  openspec/specs/greet/spec.md
  ```
- **AND** the patch changes these files and no others:
  ```text
  openspec/changes/count-words/design.md
  openspec/changes/count-words/proposal.md
  openspec/changes/count-words/specs/lines/spec.md
  ```
