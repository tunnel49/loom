# Spec Delta

## Purpose

Says how the agent's report reaches the reader of a step's pull request.

## ADDED Requirements

### Requirement: The agent's report is shown as text
Where the agent's summary is shown on a pull request, it SHALL be in a code fence it can't close,
within a size limit.

#### Scenario: A summary that tries to close its fence
- **WHEN** the agent's summary holds ```` ``` ````, `Closes #1` and an image link
- **THEN** it is shown as text inside the fence, links no issue and shows no image
