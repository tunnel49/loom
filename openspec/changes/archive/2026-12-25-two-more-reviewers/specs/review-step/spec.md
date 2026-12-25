## ADDED Requirements

### Requirement: Two more reviewers look at the same commit
The step `review-second-model` SHALL be asked what the step `review` is asked, on `claude-fable-5-2`. The step `review-general` SHALL
be asked for any problem that matters, on `claude-opus-5-6`, and SHALL be told facts about the live setup. Both SHALL hand back
findings, at the effort `high`, and get the files that `review` gets. The step `review` SHALL NOT be told those facts.

#### Scenario: The same question on another model
- **WHEN** the definitions of `review` and `review-second-model` on loom's `main` are compared
- **THEN** they differ in the model alone

#### Scenario: The general review
- **WHEN** the definitions of `review` and `review-general` on loom's `main` are compared
- **THEN** they have the same model, effort, result and files, and only the second's instructions say that a commit's id has 64 digits

#### Scenario: What a general review is given
- **WHEN** `review-general` runs for an issue and a commit that changed one file
- **THEN** its agent is told the issue, finds the repository as it is in that commit and the change to that one file, and can write to none of it
