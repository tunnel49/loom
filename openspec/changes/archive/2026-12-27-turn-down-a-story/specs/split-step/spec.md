## ADDED Requirements

### Requirement: The split step goes through its Story's cases first
The split step's agent SHALL be asked to go first through the cases that the Story's text tells of, things that really happened to somebody.
For each it SHALL be asked to say, for a person who knows nothing of the code, what happened to whom, and what would have happened instead if
the Story had been done, also when that is the same. It SHALL be asked to make up no case.

#### Scenario: Told to go through the Story's cases
- **WHEN** the step `split` runs for the issue
- **THEN** the agent is told `First go through the cases that the Story's text tells of: something that really happened, to somebody`
- **AND** the agent is told `what happened to whom, and what would have happened instead if the Story had been done`
- **AND** the agent is told `If it would have gone the same way, say that. Make up no case.`

### Requirement: The split step turns down what shouldn't be built as it is
The split step's agent SHALL be asked to turn its Story down, with the reason and with no Task and no question, when the text tells of no case
or not clearly enough, when hardly anything would have gone better or it has been put right already, and when it holds more than one Story. It
SHALL be asked to say what is missing in the first case, and in the last that it is a Proposal and which Stories it holds.

#### Scenario: Told when to turn a Story down
- **WHEN** the step `split` runs for the issue
- **THEN** the agent is told `Turn the Story down in these three cases`
- **AND** the agent is told `in a few plain sentences, and hand back no Task and no question`
- **AND** the agent is told `its text tells of no case, or not clearly enough to say this. Say what is missing`
- **AND** the agent is told `hardly anything would have gone better for anybody, or something else than its own sub-issues has put it right already`
- **AND** the agent is told `it holds more than one Story. Say that it is a Proposal, and name the Stories in it`

## MODIFIED Requirements

### Requirement: The split step asks only what a person has to answer
The split step's agent SHALL be asked to assume nothing in two cases: the work would go against a decision that is made, or it belongs in
another repository. There it SHALL be asked for a question with a suggestion, and to leave out every Task that depends on the answer. It
SHALL be told to ask nothing else.

#### Scenario: Told what to ask
- **WHEN** the step `split` runs for the issue
- **THEN** the agent is told `Assume nothing in these two cases. Ask, with what you suggest and why`
- **AND** the agent is told `leave out every Task that depends on the answer, even if none is left`
- **AND** the agent is told `the work would go against a decision that is made`
- **AND** the agent is told `the work belongs in another repository`
- **AND** the agent is told `Ask nothing else. What you can look up or settle yourself isn't a question.`
