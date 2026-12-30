## ADDED Requirements

### Requirement: An agent is told the Task as it was approved
The agent of a Step that needs a signed copy SHALL get the title, the text and the artifact `Change` of that copy, character for
character, and nothing of the title and text that the issue has now. What it gets beside them SHALL stay the same. Wherever
the Step's pull request or commit takes the issue's title, that SHALL be the approved one. Who wrote the issue last SHALL
NOT matter.

#### Scenario: The title and the text were edited
- **WHEN** a dialekt Task with an artifact `Change` was approved, its title and text were edited after that, and the Steps `implement` and `fix` and each reviewer that loom has run for it
- **THEN** each agent is told the approved title, text and change, with the line endings they were approved with, and no word that only the edited ones have

#### Scenario: Someone without Write was the last to edit
- **WHEN** someone without Write in loom ticks a box or adds a link on an approved dialekt Task, and the Step `implement` runs for it
- **THEN** the agent starts, and is told the approved title, text and change

#### Scenario: A fix of a signed Task
- **WHEN** the Step `fix` runs for an approved dialekt Task, and someone with Write in loom has written a comment on its pull request since the newest commit
- **THEN** the agent is told the approved title, text and change, and after them that comment

#### Scenario: The title of the pull request
- **WHEN** the title of a dialekt Task is edited after its approval, and the patch of the Step `implement` or `fix` has passed
- **THEN** the title and the What of the pull request that `implement` opens, and the message of the commit that `fix` pushes, have the approved title and not the edited one

#### Scenario: A Step that needs no signed copy
- **WHEN** the Step `implement` runs for a Task in loom-e2e, or the Step `propose` for one in dialekt that somebody has approved
- **THEN** its agent is told what it would be told without this rule, from the issue as it is now, and the job `prepare` fails when someone without Write in loom was the last to write that issue

### Requirement: The change of a signed Task is the one in its copy
An agent that is told a signed Task SHALL get no other change than the copy's artifact `Change`. When the copy has none, the agent
SHALL be told that the Task changes no specification. An OpenSpec change that the approved text names SHALL be treated as text:
the Step SHALL NOT hand on its files, take the pull request's Why from it or archive it.

#### Scenario: A signed Task without a change
- **WHEN** the Step `implement`, `fix` or `review` runs for an approved dialekt Task whose copy has no artifact `Change`
- **THEN** its agent is told the approved title and text, and that the Task changes no specification

#### Scenario: The approved text names an OpenSpec change
- **WHEN** the approved text of a dialekt Task has `count-words` under `## Change`, and the Step `implement` runs for it, whether or not the commit has an OpenSpec change of that name
- **THEN** the agent is told the approved title, text and artifact, is told and finds no file of `openspec/changes/count-words/`, and the pull request's Why links the Task and says that it asks for this, and its commit archives nothing

### Requirement: The issue never takes the place of a missing copy
When a Step needs a signed copy of its Task and the job `prepare` has none to read, or when the job isn't told whether the Step needs
one, the job SHALL fail and say so before the agent starts.

#### Scenario: No signed copy
- **WHEN** the job `prepare` packs the Step `implement`, `fix` or `review` for dialekt#94, is told that a signed copy is needed, and is given no copy, or one that can't be read
- **THEN** it fails, its log names tunnel49/dialekt#94 and says that its signed copy is missing or can't be read, and nothing is uploaded

#### Scenario: Not told whether a copy is needed
- **WHEN** the job `prepare` packs a Step and is told neither that a signed copy is needed nor that none is
- **THEN** it fails, its log says so, and nothing is uploaded
