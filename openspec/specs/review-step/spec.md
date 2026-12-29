# review-step Specification

## Purpose

Says what the agent of the review step is asked for, what it can see, and what it hands back.

## Requirements

### Requirement: The review step reads one commit and what it changed
The review step's agent SHALL get the issue the change is for, every file of the commit that a sandbox hands on, and what
changed from the commit where it left `main`. For a commit on `main` that SHALL be what it changed from its parent. When
GitHub doesn't say where the commit left `main`, the step SHALL fail. The agent SHALL be able to write anywhere in
its copy of the repository.

#### Scenario: What the review agent finds
- **GIVEN** the commit holds only the files:
  ```text
  docs/notes.md
  internal/greet/greet.go
  ```
- **AND** the commit changed only the file `internal/greet/greet.go`
- **AND** the agent will try to write the files:
  ```text
  docs/notes.md
  internal/greet/greet.go
  new.md
  ```
- **WHEN** the step `review` runs for the issue
- **THEN** the agent is told the issue's title and text
- **AND** the agent finds these files and no others:
  ```text
  change.diff
  docs/notes.md
  internal/greet/greet.go
  ```
- **AND** the agent finds in `change.diff` what the commit changed
- **AND** the step hands back these findings and nothing else:
  ```json
  []
  ```

#### Scenario: A pull request of two commits
- **GIVEN** the commit changed only the file `internal/greet/greet.go`
- **AND** its parent isn't on `main` and changed only the file `docs/notes.md`
- **WHEN** the step `review` runs for the issue
- **THEN** the agent finds in `change.diff` what both commits changed

#### Scenario: A commit on main
- **GIVEN** the commit is on `main`
- **AND** the commit changed only the file `internal/greet/greet.go`
- **WHEN** the step `review` runs for the issue
- **THEN** the agent finds in `change.diff` what the commit changed

#### Scenario: A commit with nothing before it
- **GIVEN** the commit is on `main`
- **AND** the commit has no parent
- **WHEN** the step `review` runs for the issue
- **THEN** the step fails, hands back nothing and says `fatal: bad revision 'HEAD^'`

#### Scenario: GitHub doesn't say where the change began
- **GIVEN** GitHub refuses to compare the commit with `main` and says `Server Error`
- **WHEN** the step `review` runs for the issue
- **THEN** the step fails, hands back nothing and says `Server Error`

### Requirement: The review step asks what will fail for real
The review step's agent SHALL be asked what will fail, or behave differently from what was intended, when the change
first runs for real, and SHALL run on Opus 5.6. The other steps' agents SHALL stay on the model they had.

#### Scenario: The review's model
- **WHEN** the step `review` runs for the issue
- **THEN** the agent is told `when this change first runs for real, what will fail or behave differently from what was intended?`
- **AND** the agent runs on the model `claude-opus-5-6`

#### Scenario: Another step's model
- **GIVEN** the step `greet` is defined as:
  ```yaml
  instructions: Greet the reader in README.md.
  permissions:
    writable: ["/README.md"]
  policy:
    allow: ["/README.md"]
  ```
- **WHEN** the step `greet` runs for the issue
- **THEN** the agent runs on the model `sonnet`

### Requirement: A review hands back findings
A step whose result is findings SHALL hand back a list of them, which may be empty, and no patch. Each finding SHALL have
a weight, `block`, `soon` or `note`, a place in the code, and what goes wrong and when. There SHALL be no verdict.

#### Scenario: A review that finds something
- **GIVEN** the agent will hand back the findings:
  ```json
  [{"weight": "block", "place": "internal/greet/greet.go:3", "problem": "It greets nobody."}]
  ```
- **WHEN** the step `review` runs for the issue
- **THEN** the step hands back these findings and nothing else:
  ```json
  [{"weight": "block", "place": "internal/greet/greet.go:3", "problem": "It greets nobody."}]
  ```
- **AND** what the step hands back can be read only with the key

#### Scenario: The agent answers in another form
- **WHEN** the agent hands back a finding with a weight that isn't one of the three
- **THEN** it is refused and told why, and can hand back its findings again

#### Scenario: No findings handed back
- **GIVEN** the agent will hand back no list of findings
- **WHEN** the step `review` runs for the issue
- **THEN** the step fails, hands back nothing and says `the agent stopped without handing back a list of findings`

### Requirement: A review stays on the model it names
A step whose result is findings SHALL hand back findings only of the model that its definition names. When that model
refuses the request, the act job SHALL fail and say that the model refused. The other steps' agents SHALL start with the
command they had.

#### Scenario: The reviewer's model refuses
- **WHEN** the model that a review names refuses its request for safety
- **THEN** the act job fails, its error names the model and says that it refused, and nothing is uploaded

#### Scenario: No other model for a review
- **WHEN** a step whose result is findings starts its agent
- **THEN** Claude Code is told not to go on with another model after a refusal

#### Scenario: A step that isn't a review
- **WHEN** a step whose result is a patch starts its agent
- **THEN** Claude Code is told nothing about refusals

### Requirement: The review step makes a high effort
The review step's agent SHALL run at the effort `high`, whichever version of Claude Code runs it.

#### Scenario: The review's effort
- **WHEN** the review step runs
- **THEN** Claude Code is started with the level `high`

### Requirement: Two more reviewers look at the same commit
Beside `review`, the steps `review-general` and `review-with-history` SHALL review a commit. The question of `review` SHALL NOT
be asked on a second model. The step `review-general` SHALL be asked for any problem that matters, on `claude-opus-5-6`, and
SHALL be told facts about the live setup. It SHALL hand back findings, at the effort `high`, and get the files that `review`
gets. The step `review` SHALL NOT be told those facts.

#### Scenario: The same question on another model
- **WHEN** a build reads from the definitions on loom's `main` which steps review
- **THEN** it finds `review`, `review-general` and `review-with-history`, and not `review-second-model`

#### Scenario: The general review
- **WHEN** the definitions of `review` and `review-general` on loom's `main` are compared
- **THEN** they have the same model, effort, result and files, and only the second's instructions say that a commit's id has 64 digits

#### Scenario: What a general review is given
- **WHEN** `review-general` runs for an issue and a commit that changed one file
- **THEN** its agent is told the issue, finds the repository as it is in that commit and the change to that one file, and can write to all of it

### Requirement: A second reviewer is given the discussion
The step `review-with-history` SHALL be given the discussion, and be asked what the step `review` is asked, on the same
model, with the same files. It SHALL also be asked for what goes against something the discussion settled and the change
doesn't mention. The step `review` SHALL NOT be given the discussion.

#### Scenario: The two reviewers' definitions
- **WHEN** the definitions of `review` and `review-with-history` on loom's `main` are compared
- **THEN** they name the same model, result and files, every paragraph of the first's instructions is in the second's, and only the second asks for the discussion

#### Scenario: The same commit, with and without the history
- **WHEN** `review` and `review-with-history` run for the same commit and the same issue, which names a change and has a comment by someone with Write in loom
- **THEN** both agents find the same files and are told the change, and only the second is told the comment
