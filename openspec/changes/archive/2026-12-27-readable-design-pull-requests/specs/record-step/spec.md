## ADDED Requirements

### Requirement: The record step's agent says what is decided and why
The record step's agent SHALL be asked, beside its report, for the title, the What and the Why of its pull request, written for
someone who has read neither the issue nor the record. The title SHALL state the decision, the What what holds from now on, and the
Why the reason, as far as the issue gives one. It SHALL be asked to name no issue, pull request, person or address there, and to
leave the three out when it wrote no record.

#### Scenario: Told to say what is decided and why
- **WHEN** the step `record` runs for an issue
- **THEN** its agent is told what the title, the What and the Why each have to say, for whom they are, what they may not name, and to hand back its report alone when it wrote no record
