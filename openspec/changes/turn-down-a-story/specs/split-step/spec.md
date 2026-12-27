## ADDED Requirements

### Requirement: The split step says first what its Story means
The split step's agent SHALL be asked to say first, in one or two plain sentences, what the Story means and what someone gets from it, so
that a person who knows nothing of the code understands it. For that it SHALL be asked to go only by the Story's title and text.

#### Scenario: Told to say what the Story means
- **WHEN** the step `split` runs for the issue
- **THEN** the agent is told `in one or two plain sentences, what the Story means and what someone gets from it`
- **AND** the agent is told `so that a person who knows nothing of the code understands it`
- **AND** the agent is told `Go only by its title and text for that, and not by what its sub-issues or the repository tell you`

### Requirement: The split step turns down what shouldn't be built as it is
The split step's agent SHALL be asked to turn its Story down, with the reason and with no Task and no question, in three cases: it can't say
what the Story means or what someone gets from it, the work would really have prevented or given next to nothing, or the Story is several
features in one. It SHALL be asked to say what is unclear in the first case, and in the last that it is a Proposal and which features it has.

#### Scenario: Told when to turn a Story down
- **WHEN** the step `split` runs for the issue
- **THEN** the agent is told `Turn the Story down in these three cases`
- **AND** the agent is told `in a few plain sentences, and hand back no Task and no question`
- **AND** the agent is told `you can't say what it means or what someone gets from it. Say what is unclear`
- **AND** the agent is told `its work, that of its sub-issues included, would really have prevented or given next to nothing`
- **AND** the agent is told `it is several features in one. Say that it is a Proposal, and name the features`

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
