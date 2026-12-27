## ADDED Requirements

### Requirement: A review stays on the model it names
A step whose result is findings SHALL hand back findings only of the model that its definition names. When that model
refuses the request, the act job SHALL fail and say that the model refused. The other steps' agents SHALL start with the
command they had.

#### Scenario: The reviewer's model refuses
- **WHEN** the model that a review names refuses its request for safety
- **THEN** the act job fails, its error names the model and says that it refused, and nothing is uploaded

#### Scenario: No other model for a review
- **WHEN** a step whose result is findings starts its agent
- **THEN** Claude Code is told not to go on with another model after a refusal

#### Scenario: A step that isn't a review
- **WHEN** a step whose result is a patch starts its agent
- **THEN** Claude Code is told nothing about refusals
