## MODIFIED Requirements

### Requirement: The split step turns down what shouldn't be built as it is
The split step's agent SHALL be asked to turn its Story down, with the reason and with no Task and no question, when no case is left that the
Story would have changed, that isn't put right already and whose cost to somebody the text tells, and when it holds more than one Story. It
SHALL be asked to say what is missing in the first case, and in the last that it is a Proposal and which Stories it holds.

#### Scenario: Told when to turn a Story down
- **WHEN** the step `split` runs for the issue
- **THEN** the agent is told `Turn the Story down in these two cases`
- **AND** the agent is told `in a few plain sentences, and hand back no Task and no question`
- **AND** the agent is told `no case is left once you take out those that would have gone the same way`
- **AND** the agent is told `those that something else than the Story's own sub-issues has put right already`
- **AND** the agent is told `those where the text doesn't tell what it cost somebody. Say what is missing`
- **AND** the agent is told `it holds more than one Story. Say that it is a Proposal, and name the Stories in it`
