## ADDED Requirements

### Requirement: An outdated change isn't built
When a requirement that the issue's change modifies, removes or renames has another text in the step's commit than in the
commit that last edited the change, the run of the step `implement` SHALL stop before the agent starts. The prepare job's
log SHALL name each such requirement with its spec and link the commit that last edited the change, and SHALL say that
the change has to be brought up to date first. Differences in spaces and line breaks alone SHALL NOT count.

#### Scenario: The requirement was edited afterwards
- **WHEN** a change modifies a requirement, and another commit on `main` has since added words to that requirement
- **THEN** the prepare job fails, its log names the requirement and its spec and links the commit that last edited the change, and nothing is uploaded

#### Scenario: The change was brought up to date
- **WHEN** the change's folder was edited on `main` after that
- **THEN** the change is built

#### Scenario: Something else in the spec was edited
- **WHEN** another requirement of the same spec was edited after the change was, or the text of the change's own was only broken into other lines
- **THEN** the change is built

#### Scenario: The history can't be read
- **WHEN** GitHub refuses to give the commit that last edited the change, or the spec as it was then
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded
