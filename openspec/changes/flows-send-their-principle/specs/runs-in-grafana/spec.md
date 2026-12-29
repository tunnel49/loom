## ADDED Requirements

### Requirement: Grafana gets the principle of each step
With each step's span, the flow SHALL send one more that names the principle the step worked for, with the step's name, start, end,
failure and link. The principle SHALL be the field Pillar of the flow's issue or, when it is empty there, of the nearest issue above that
has it. When none has it, the span SHALL name no principle. These spans SHALL be in a trace other than the change's and the Themes'.

#### Scenario: A Task whose Story has a principle
- **WHEN** a build with the steps `implement` and `review` has ended, the field Pillar is empty on its Task, and it is "Hand over goals, not tasks" on its Story
- **THEN** Grafana has one span of `implement` and one of `review` for "Hand over goals, not tasks", each with the step's start, end and link

#### Scenario: A Task with a principle of its own
- **WHEN** a step has ended, and the field is "Fix the machinery, not the output" on its Task and "Hand over goals, not tasks" on the Story
- **THEN** Grafana has one span of the step for "Fix the machinery, not the output", and none for "Hand over goals, not tasks"

#### Scenario: The nearest issue above that has a principle
- **WHEN** a step has ended, the field is empty on its Task and on the Story, and the two issues above the Story, both in another repository, have different principles
- **THEN** Grafana has one span of the step for the principle of the issue right above the Story, and none for the other

#### Scenario: Work for no principle
- **WHEN** a step has ended, and the field is empty on its issue and on every issue above it
- **THEN** Grafana has one span that says so of the step: it has the step's start and end, and neither a principle nor a position

#### Scenario: A failed step and its principle
- **WHEN** the step `implement` fails with "the patch changes nothing", and its Task has a principle
- **THEN** the span of `implement` for that principle is marked as failed and holds that reason

#### Scenario: A principle and two Themes
- **WHEN** a build has ended whose Task has a principle and is in two Themes
- **THEN** Grafana has one span of each step for the principle, the Themes have the spans they would have without it, and the trace of the change has each step once

### Requirement: Grafana gets all nine principles
When a flow ends, however it ends, it SHALL send a span without length for each of the nine principles, also when GitHub doesn't give the
field. Every span that names one of the nine SHALL hold its position, from 1 to 9. A value of the field that is none of the nine SHALL be
sent as it stands in GitHub, without a position.

#### Scenario: Principles that nothing was done for
- **WHEN** a build has ended, whether well or not, and the field is empty on its issue and on every issue above it
- **THEN** Grafana has nine spans without length at the build's end, one for each of these principles with its position:
  1. "Expand span and batch by improving the machinery"
  2. "Hand over goals, not tasks"
  3. "The agent sees and acts wherever a human can"
  4. "Fix the machinery, not the output"
  5. "Define and enforce the qualities you care about"
  6. "The agent isn't done until the checks pass"
  7. "Value flows faster as span and batch grow"
  8. "Humans spend their time on problems, not on reviewing"
  9. "No human reads or writes code"

#### Scenario: The eighth principle
- **WHEN** a step has ended, and the field is "Humans spend their time on problems, not reviewing" on its issue
- **THEN** the span of the step is for "Humans spend their time on problems, not on reviewing" and has the position 8

#### Scenario: A value that is none of the nine
- **WHEN** a build has ended, and the field is "Hand over goals" on its issue
- **THEN** the span of each step is for "Hand over goals" and has no position, and the spans without length are for the nine alone

### Requirement: Without the principle, the rest is sent
When GitHub doesn't give the field, or an issue above that is needed to find it, the flow SHALL send no span that names a step's principle, nor one
that says it has none. It SHALL send everything else and end as it would have. The run page SHALL have one warning about the
principles with the reason, however many steps the flow ran. Without Grafana's settings, the flow SHALL not ask GitHub for the field.

#### Scenario: GitHub refuses the field
- **WHEN** GitHub answers 403 each time a build with several steps asks for the field
- **THEN** the build ends well, Grafana has its steps, its Themes and the nine spans without length, but no step's span for a principle or for none, and the run page has one warning with the status and the text of the answer

#### Scenario: GitHub refuses with the status 200
- **WHEN** GitHub answers the question for the field with the status 200 and the error "Resource not accessible by integration"
- **THEN** no span says which principle a step worked for, or that it was none, and the run page has one warning with that text

#### Scenario: GitHub refuses the issue above
- **WHEN** the field is empty on the flow's issue, and GitHub answers 403 when it is asked for the field of the issue above
- **THEN** no span says which principle a step worked for, or that it was none, and the run page has one warning about the principles with the status and the text of the answer

#### Scenario: GitHub doesn't answer about the principle
- **WHEN** a step has ended, and GitHub never answers the question for the field
- **THEN** Grafana has the step and its Themes, and the run page has one warning about the principles

#### Scenario: No settings and no principle
- **WHEN** a build runs without Grafana's address, user and key
- **THEN** GitHub isn't asked for the field, and the run page has no warning about it
