## MODIFIED Requirements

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
- **THEN** its agent is told the issue, finds the repository as it is in that commit and the change to that one file, and can write to none of it
