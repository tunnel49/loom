## ADDED Requirements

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
