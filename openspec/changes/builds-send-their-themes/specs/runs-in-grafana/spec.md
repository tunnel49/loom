## ADDED Requirements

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
