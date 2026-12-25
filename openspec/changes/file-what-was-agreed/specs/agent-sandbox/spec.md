## ADDED Requirements

### Requirement: A step that hands back issues gets loom's prompt for it
The act job SHALL give the agent of a step whose result is issues the prompt on loom's `main` for that kind of result, and
neither the one for patches nor the one for findings. A definition whose result is none of the kinds there are SHALL be refused.

#### Scenario: The prompt of a step that hands back issues
- **WHEN** the act job runs for a step whose result is issues
- **THEN** the model gets loom's prompt for issues beside the step's instructions, and not the ones for patches and findings

#### Scenario: A kind of result that doesn't exist
- **WHEN** the prepare job runs for a step whose definition has the result `issue`
- **THEN** the job fails, its log has that word and the kinds there are, and nothing is uploaded

### Requirement: The refine step works on an idea or a Story of loom's
The run of the step `refine` SHALL stop before the agent starts unless its issue is one of loom's and is of the type Story, or
is an idea: of the type Capture, with the label `idea`. Its agent SHALL be told which of the two the issue is.

#### Scenario: An idea and a Story
- **WHEN** the step `refine` runs for a Capture of loom's with the label `idea`, or for a Story of loom's
- **THEN** its agent is told the issue's title and text, and in the first case that it is an idea, in the second that it is a Story

#### Scenario: Another kind of issue
- **WHEN** the step `refine` is started for a Task, for a Capture without the label `idea`, or for an issue without a type
- **THEN** the prepare job fails, its log says what the issue is and what the step works on, and nothing is uploaded

#### Scenario: An issue in another repository
- **WHEN** the step `refine` is started for an issue of loom-e2e, or without an issue
- **THEN** the prepare job fails, its log says that the step works on loom's own issues, and nothing is uploaded

### Requirement: The refine step is told what is filed already
After its issue, the refine step's agent SHALL be told each issue of loom's, open or closed, that is a sub-issue of it or links
it: its number, type, title and text, and whether it is open. Of one that neither the App `tunnel49-loom-finalize` nor someone
with Write in loom was the last to write, it SHALL be told the number alone.

#### Scenario: What was filed before
- **WHEN** the step `refine` runs for a Story with an open Task as its sub-issue, filed by the App, and a closed Story that links it, last written by someone with Write in loom
- **THEN** its agent is told, after the issue, the number, type, title and text of both, and that the first is open and the second closed

#### Scenario: An issue that is a sub-issue and links it
- **WHEN** a Task is a sub-issue of the step's issue and its text links that issue too
- **THEN** the agent is told of it once

#### Scenario: Nothing is filed yet
- **WHEN** the step `refine` runs for an issue without sub-issues that no issue links
- **THEN** its agent is told that nothing is filed yet

#### Scenario: What isn't an issue of loom's
- **WHEN** a pull request of loom's and an issue of weave's link the step's issue
- **THEN** its agent is told of neither

#### Scenario: Written by someone without Write
- **WHEN** someone without Write in loom was the last to write an issue that links the step's issue
- **THEN** its agent is told that issue's number and neither its title nor its text

#### Scenario: A long history
- **WHEN** the link to the step's issue is the 101st event in that issue's timeline
- **THEN** its agent is told of the issue that has it

#### Scenario: GitHub refuses the list
- **WHEN** GitHub refuses the sub-issues, the timeline or one of the issues
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded
