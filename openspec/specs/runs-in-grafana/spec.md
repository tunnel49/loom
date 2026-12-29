# runs-in-grafana Specification

## Purpose

What the factory's flows send to Grafana Cloud as they run, so that one trace shows how an issue became a pull request,
and what happens when Grafana can't take it.

## Requirements

### Requirement: Grafana gets each run as it ends
When a step of a flow has ended, the flow SHALL send Grafana a span with the step's name, its start and end, whether it failed, and
a link to its run. A review's span SHALL hold its numbers of findings. The opening of a pull request SHALL be a span with its link. When the
flow ends, it SHALL send a span of itself, above the others. All spans SHALL name the change, such as `loom#41`, and all of one
issue SHALL be in one trace.

#### Scenario: A build with a review
- **WHEN** a build of issue 41 in loom-e2e runs `implement`, which opens pull request 42, and then one review that finds one `block` and two `soon`
- **THEN** Grafana has one trace with the spans `build loom-e2e#41`, and under it `implement`, `PR 42 opened` and `review`, each with its link, and `review` has the numbers 1 and 2

#### Scenario: While the build still runs
- **WHEN** `implement` has opened its pull request, and the review of it still runs
- **THEN** Grafana already has the spans `implement` and `PR 42 opened`

#### Scenario: A step that failed
- **WHEN** the step `implement` fails with "the patch changes nothing"
- **THEN** its span and the build's are marked as failed, and hold that reason

#### Scenario: A second build of the same issue
- **WHEN** a build of issue 41 has failed, and another build of issue 41 ends well
- **THEN** both builds are in the same trace, each with its own steps under it

#### Scenario: The other flows
- **WHEN** the flow `review`, `propose` or `record` has ended
- **THEN** Grafana has a span of that flow by its name, and one of each step it ran

#### Scenario: A build that is cancelled
- **WHEN** a build is cancelled while its step runs
- **THEN** Grafana gets the span of the step and of the build, both marked as failed

### Requirement: Grafana never changes how a flow ends
Without Grafana's settings, a flow SHALL send nothing and say nothing of it. When Grafana refuses a request or can't be reached, the
flow SHALL try for at most one minute, go on, and end as it would have. The run page SHALL then have one warning with
Grafana's own answer. Neither the job's log nor what Temporal keeps SHALL hold the key.

#### Scenario: No settings
- **WHEN** a build runs without Grafana's address, user and key
- **THEN** no request is made to Grafana, and the run page has no warning about it

#### Scenario: Only some of the settings
- **WHEN** a build has Grafana's address but no key
- **THEN** no request is made to Grafana, and the run page has a warning that names the setting that is missing

#### Scenario: Grafana refuses the key
- **WHEN** Grafana answers 401 to every request of a build that opens a pull request
- **THEN** the build succeeds with its link, the run page has one warning with the status and the text of the answer, and the key is not in the log

#### Scenario: Grafana fails once
- **WHEN** Grafana answers 503 to a request, and takes it when it is sent again
- **THEN** each span is in Grafana once, and the run page has no warning

### Requirement: Grafana gets the Themes of each step
With each step's span, the flow SHALL send one more for each open Theme that lists the flow's issue or an issue above it, with the
Theme's name and the step's name, start, end, failure and link. When no Theme does, there SHALL be one without a Theme. When the flow ends, it SHALL
send a span without length for every open Theme, and one without a Theme. These spans SHALL be in a trace other than the change's.

#### Scenario: A Task in two Themes
- **WHEN** the step `implement` of a build has ended, and its issue's Story is listed by the open Themes "Tests" and "Planning"
- **THEN** Grafana has a span of `implement` for "Tests" and one for "Planning", each with the step's start, end and link

#### Scenario: A Task in no Theme
- **WHEN** a step has ended, and no open Theme lists its issue or an issue above it
- **THEN** Grafana has one span of that step beside the change's own, and it names no Theme

#### Scenario: A Theme that nothing was done for
- **WHEN** a build has ended, and the open Theme "Governance" lists neither its issue nor an issue above it
- **THEN** Grafana has a span without length for "Governance", and none of a step

#### Scenario: An issue that a Theme only mentions
- **WHEN** a Theme names the issue in its text, outside the list under its heading "Issues"
- **THEN** no step of the issue is sent for that Theme

#### Scenario: A change is followed
- **WHEN** a build in two Themes has ended, and the trace of its change is opened
- **THEN** the trace has each step once

### Requirement: Without the Themes, the rest is sent
When GitHub doesn't give the open Themes or the issues above, the flow SHALL send Grafana everything else as it would have, and no
span for a Theme, also not one without a Theme. It SHALL end as it would have. The run page SHALL have one warning with GitHub's own answer. Without
Grafana's settings, the flow SHALL not ask GitHub for Themes.

#### Scenario: GitHub refuses
- **WHEN** GitHub answers 403 when a build asks for the open Themes
- **THEN** the build ends well, Grafana has its steps but no span for a Theme, and the run page has one warning with the status and the text of the answer

#### Scenario: No settings and no Themes
- **WHEN** a build runs without Grafana's address, user and key
- **THEN** GitHub isn't asked for Themes, and the run page has no warning about them

### Requirement: Grafana gets the title of the issue
Every span that names a change SHALL also hold the title that the change's issue has while the flow runs. All spans that one flow sends
SHALL hold the same title. When GitHub doesn't give the title, the flow SHALL send its spans without one and end as it would have, and
the run page SHALL have one warning with GitHub's own answer. Without Grafana's settings, the flow SHALL not ask GitHub for the title.

#### Scenario: A build of an issue with a title
- **WHEN** a build of issue 41 in loom-e2e, titled "Tally counts words too", has ended
- **THEN** each of its spans in Grafana names the change `loom-e2e#41` and has the title "Tally counts words too"

#### Scenario: The title changes while a build runs
- **WHEN** issue 41 gets another title after the build's first span was sent
- **THEN** the build's later spans have the same title as its first

#### Scenario: GitHub doesn't give the title
- **WHEN** GitHub answers 403 when a build asks for its issue's title
- **THEN** the build ends well, Grafana has its spans without a title, and the run page has one warning with the status and the text of the answer

#### Scenario: No settings and no title
- **WHEN** a build runs without Grafana's address, user and key
- **THEN** GitHub isn't asked for the title, and the run page has no warning about it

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

#### Scenario: GitHub refuses the issue above
- **WHEN** the field is empty on the flow's issue, and GitHub answers 403 when it is asked for the field of the issue above
- **THEN** no span says which principle a step worked for, or that it was none, and the run page has one warning about the principles with the status and the text of the answer

#### Scenario: GitHub doesn't answer about the principle
- **WHEN** a step has ended, and GitHub never answers the question for the field
- **THEN** Grafana has the step and its Themes, and the run page has one warning about the principles

#### Scenario: No settings and no principle
- **WHEN** a build runs without Grafana's address, user and key
- **THEN** GitHub isn't asked for the field, and the run page has no warning about it
