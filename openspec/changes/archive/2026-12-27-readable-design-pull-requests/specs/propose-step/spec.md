## ADDED Requirements

### Requirement: The propose step's agent says what changes and why
The propose step's agent SHALL be asked, beside its report, for the title, the What and the Why of its pull request, written for
someone who has read neither the Task nor the change. The title and the What SHALL say what will be so once the change is built, and
the Why why that is needed. It SHALL be asked to name no issue, pull request, person or address there, and to leave the three out
when it wrote no change.

#### Scenario: Told to say what changes and why
- **GIVEN** the issue names the change `count-words`
- **WHEN** the step `propose` runs for the issue
- **THEN** the agent is told `They are for someone who has read neither the Task nor the change`
- **AND** the agent is told `title: what will be true once the change is built, so that it makes sense when read alone`
- **AND** the agent is told `what: what will be different once the change is built`
- **AND** the agent is told `why: why that is needed, with what went wrong or was missing`
- **AND** the agent is told `name no issue, pull request, person or address in them`
- **AND** the agent is told `If you wrote no change, hand back the report alone`
