## MODIFIED Requirements

### Requirement: Only what someone with Write in loom wrote in a discussion reaches an agent
A comment that someone without at least the role Write in loom was the last to write SHALL be left out, and the prepare
job's log SHALL name whose it was. The only exceptions SHALL be two kinds of comment on loom's own issues that
`github-actions[bot]` was the last to write: an answer, which begins with `<!-- loom:answer`, and the reason why no design was
written, which begins with `<!-- loom:no-design`. The agent SHALL get both as the factory's, and only the first as an answer.

#### Scenario: Someone without Write
- **WHEN** an issue has a comment by someone with Write in loom, one by someone without it, one by an App, and one by someone with Write that someone without it was the last to change
- **THEN** the model gets the first alone, and the prepare job's log names who wrote the others and none of their text

#### Scenario: The factory's own answer
- **WHEN** a step that asks for the discussion runs for an issue with a comment by someone with Write in loom, an answer of the factory after it, and then another by that person
- **THEN** the model gets all three in that order, the second word for word and as written by the factory

#### Scenario: The factory's reason for no design
- **WHEN** the step `discuss` runs for one of loom's issues with a comment by `github-actions[bot]` that begins with `<!-- loom:no-design`, and after it one by someone with Write in loom
- **THEN** the model gets both in that order, the first word for word and as the factory's reason for writing no design, and not as an answer

#### Scenario: Someone changes the factory's answer
- **WHEN** an answer of the factory was last changed by someone with Write in loom, or by someone without it
- **THEN** the model gets the first as written by that person, and not the second, whose last writer the prepare job's log names

#### Scenario: What only looks like the factory's answer
- **WHEN** an issue of loom's has a comment by `github-actions[bot]` without either mark, one with a mark by someone without Write in loom, and an issue in another repository has one by `github-actions[bot]` with a mark
- **THEN** the model gets none of the three, and the prepare job's log names who wrote them
