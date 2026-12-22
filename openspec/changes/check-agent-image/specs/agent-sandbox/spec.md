## ADDED Requirements

### Requirement: Only an image built on loom's main runs
The sandbox SHALL start the agent only from an image whose build provenance it has checked to
name loom, its `main` and its image workflow.

#### Scenario: An image built on loom's main
- **WHEN** the act job is given an image whose provenance names loom, `main` and the image workflow
- **THEN** it pulls that image, ready for the agent to start from

#### Scenario: An image from elsewhere
- **WHEN** the act job is given an image whose provenance names another repository, branch or workflow, or that has none
- **THEN** it refuses to run it, and no agent starts

#### Scenario: A check that can't be made
- **WHEN** the provenance can't be checked, because GitHub or the registry refuses or doesn't answer
- **THEN** no agent starts, and the job's log holds the reason given
