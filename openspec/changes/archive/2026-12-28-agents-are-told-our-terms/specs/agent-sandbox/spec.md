## ADDED Requirements

### Requirement: What loom tells an agent has our terms as the glossary has them
What loom itself tells a Step's agent SHALL write loom's terms as `docs/glossary.md` does: the prompt, the Step's instructions, the lines around the
issue, and what a form says of its parts. A word that is also a term SHALL have a capital only where the term is meant. OpenSpec's own words, and
names that code reads, SHALL stay as they are.

#### Scenario: The approved Change
- **WHEN** the Step `fix` runs for an issue that names a Change
- **THEN** its agent is told `You carry out one Step of a software factory`, `The OpenSpec Change to build`, `The Change below is already built in this repository` and, in its form, `something other than the approved Change`

#### Scenario: Any change to files
- **WHEN** the Step `review-with-history` runs for an issue that names a Change
- **THEN** its agent is told `Review the change in change.diff` and `the agent that wrote the change never saw`, both in lower case, and `the Change is what was approved` and `which the Change above was written for`, both with a capital

#### Scenario: A name that code reads
- **WHEN** the Step `split` runs for a Story
- **THEN** its agent is told `change: a name for its OpenSpec Change`, and its form still names that part `change`
