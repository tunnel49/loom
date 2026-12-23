## ADDED Requirements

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
