## ADDED Requirements

### Requirement: Grafana gets when each Theme last moved
When a flow ends, it SHALL send Grafana, with each open Theme, the time when an issue of that Theme was last closed as completed: one that
the Theme lists, or one below it. It SHALL look back 14 days, and send 0 for a Theme without such an issue. When GitHub doesn't
give these times, the flow SHALL send everything else as it would have and end as it would have, and the run page SHALL have one
warning with GitHub's own answer.

#### Scenario: A Theme that moved
- **WHEN** a build ends, and the open Theme "Governance" lists a Story whose Task was closed as completed at 09:56 today, later than its others
- **THEN** Grafana gets 09:56 today as the time when "Governance" last moved

#### Scenario: Work that the factory didn't do
- **WHEN** a build ends, and the last issue completed in the Theme "Governance" was one that no flow worked on
- **THEN** Grafana gets the time when that issue was closed

#### Scenario: A Theme that stands still
- **WHEN** a build ends, and no issue of the open Theme "Backstage catalogue" was completed in the last 14 days
- **THEN** Grafana gets 0 for "Backstage catalogue"

#### Scenario: An issue that was dropped
- **WHEN** the last issue closed in a Theme was closed as not planned, and the one before it as completed
- **THEN** Grafana gets the time of the one that was completed

#### Scenario: GitHub refuses the closed issues
- **WHEN** GitHub gives the open Themes, and answers 403 when a build asks for the closed issues
- **THEN** the build ends well, Grafana has its steps and Themes but no time when a Theme moved, and the run page has one warning with the status and the text of the answer
