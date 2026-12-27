## ADDED Requirements

### Requirement: The split step takes the smaller reading of its Story
Where the Story can be read as asking for less or for more, the split step's agent SHALL be asked to settle that on the smaller reading, to
hand back no Task for the rest, and to say so in each Task that rests on it, as with everything else that the Task assumes. It SHALL still be
asked to cover in full what the Story clearly asks for.

#### Scenario: Told to take the smaller reading
- **WHEN** the step `split` runs for the issue
- **THEN** the agent is told `build the Task on that, and say so in each Task that rests on it`
- **AND** the agent is told `Where it can be read as asking for less or for more, settle that on the smaller reading`
- **AND** the agent is told `hand back no Task for the rest`
- **AND** the agent is told `What it clearly asks for is still covered in full.`
