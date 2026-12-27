## REMOVED Requirements

### Requirement: The split step lists what is unclear
**Reason**: It left out every Task that rests on something unclear, so real Stories got questions and no Task.
**Migration**: "The split step builds on its suggestion and says so" and "The split step asks only what a person has to answer" take its
place.

## ADDED Requirements

### Requirement: The split step builds on its suggestion and says so
Where the Story leaves something open, the split step's agent SHALL be asked to settle it as it would suggest, also when it is a choice
that nobody has made yet, to hand back the Task built on that, and to say in each Task that rests on it what the Task assumes and why.

#### Scenario: Told to say what a Task assumes
- **WHEN** the step `split` runs for the issue
- **THEN** the agent is told `where the Story leaves something open, also a choice that nobody has made yet, settle it as you would suggest`
- **AND** the agent is told `build the Task on that, and say so in each Task that rests on it`
- **AND** the agent is told `assumes: each thing that the Task takes as settled and the Story leaves open, with why you settled it so`

### Requirement: The split step asks only what a person has to answer
The split step's agent SHALL be asked to assume nothing in three cases: the Story doesn't say what is gained or by whom, the work would
go against a decision that is made, or it belongs in another repository. There it SHALL be asked for a question with a suggestion, and to
leave out every Task that depends on the answer. It SHALL be told to ask nothing else.

#### Scenario: Told what to ask
- **WHEN** the step `split` runs for the issue
- **THEN** the agent is told `Assume nothing in these three cases. Ask, with what you suggest and why`
- **AND** the agent is told `leave out every Task that depends on the answer, even if none is left`
- **AND** the agent is told `the Story doesn't say what is gained, or by whom`
- **AND** the agent is told `the work would go against a decision that is made`
- **AND** the agent is told `the work belongs in another repository`
- **AND** the agent is told `Ask nothing else. What you can look up or settle yourself isn't a question.`
