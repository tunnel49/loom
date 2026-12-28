## REMOVED Requirements

### Requirement: The pull request gives the change's reason
**Reason**: A proposal's Why is written for whoever builds the change and is often long, and without a change there was no reason at all.
**Migration**: "The pull request of a build says what and why" takes its place.

## MODIFIED Requirements

### Requirement: The pull request follows the conventions
The pull request's title, its description and the commit message SHALL follow `docs/conventions.md`. They SHALL come from fixed
templates and from the title, the What and the Why that the agents of the steps `implement`, `propose` and `record` hand back for
them, and SHALL hold no other text from the agent. The commit message of the step `fix`, which opens no pull request, SHALL come from
the issue's title.

#### Scenario: The repo's check of the title and description
- **WHEN** loom's check `pr-title` runs on a pull request that finalize opened
- **THEN** it passes

#### Scenario: A long issue title
- **WHEN** the step `implement` ran on an issue whose title has 70 characters, and its agent handed back a title of 54 characters
- **THEN** the pull request's title is `feat: ` and those 54 characters, and loom's check `pr-title` passes on it

#### Scenario: A fix's commit message
- **WHEN** the step `fix` pushes its commit for an issue whose title has 70 characters
- **THEN** the commit's message begins with `fix: `, is cut after a whole word of the issue's title, ends in `…` and has at most 60 characters

### Requirement: No pull request without a title, a What and a Why that fit
When the agent of the step `implement`, `propose` or `record` changed files, the step SHALL fail if the title, the What or the Why is
missing or empty, if the title has more than 60 characters with its type, or if the title would close or mention an issue, a pull request
or a person, or keep ci from starting. Nothing SHALL be pushed then, no pull request SHALL be opened, and the run page SHALL say what is wrong.

#### Scenario: A title that is too long
- **WHEN** the agent hands back a title of 55 characters
- **THEN** the step fails, nothing is pushed, and the run page says how long the title is and that 54 characters are the most

#### Scenario: A title that names an issue or a person
- **WHEN** the agent hands back the title `counting fixes #1`, `counting closes gh-1`, `counting is what @octocat wants`, or one that holds an issue's address
- **THEN** the step fails, nothing is pushed, and the run page says that the title names an issue, a pull request, a person or an address

#### Scenario: A title that keeps ci from starting
- **WHEN** the agent hands back the title `counting takes [skip ci]`, or one with another of the words that GitHub takes for that
- **THEN** the step fails, nothing is pushed, and the run page says that the title keeps ci from starting

#### Scenario: No text for the pull request
- **WHEN** the agent has changed a file, and hands back no title, What or Why, or one of them empty
- **THEN** the step fails, nothing is pushed, and the run page says which is missing

#### Scenario: Nothing was changed
- **WHEN** the agent changed no file and hands back its report alone
- **THEN** the finalize job fails, and the run page says that the patch changes nothing, and not that a text is missing

### Requirement: An agent can correct its title while it runs
The agent of the step `implement`, `propose` or `record` SHALL be held, while it still runs, to a title of 1 to 54 characters without
`#` and `@`, and to a What and a Why that aren't empty. A text that breaks this SHALL be given back to the agent with the reason, and
SHALL NOT end the step before the agent has tried 20 times.

#### Scenario: What the agent is held to
- **WHEN** the step `implement`, `propose` or `record` starts its agent
- **THEN** the form that the agent has to hand its texts back in takes a title of 54 characters, and takes none of 55 characters, no empty one and none that holds `#` or `@`, and the agent has 20 tries

## ADDED Requirements

### Requirement: The pull request of a build says what and why
The title of a pull request that the step `implement` opens SHALL be `feat: ` and the title that its agent handed back, never cut. It
SHALL begin in lower case, but for a first word such as HTTP or GitHub, and end without a full stop. The What SHALL be the agent's, as
one paragraph. The Why SHALL be the agent's, as one paragraph, and then one that links the issue. Neither the issue's title nor the Why of
a change's proposal SHALL be put in.

#### Scenario: A build with a design
- **WHEN** the step `implement` ran on issue 7 of loom-e2e, "Count words", which names a change whose proposal gives a reason, and its agent handed back the title `words in a file are counted`, a What and a Why
- **THEN** the pull request's title is `feat: words in a file are counted`, its description has under `## What` the agent's What alone, and under `## Why` the agent's Why and then the paragraph that links issue 7, its last line is `Closes tunnel49/loom-e2e#7`, and it holds nothing of the proposal's reason

#### Scenario: A build without a design
- **WHEN** the same happens on an issue that names no change
- **THEN** the pull request has the agent's title, What and Why, the link to the issue and the last line in the same places

#### Scenario: A build of a part of a change
- **WHEN** the agent ticked two of the change's three tasks and handed back a title, a What and a Why
- **THEN** the description has the agent's What and Why, and still says under "Not archived" that the third task isn't ticked

#### Scenario: A build's title written as a sentence
- **WHEN** the agent of the step `implement` hands back the title `Words in a file are counted.`
- **THEN** the pull request's title is `feat: words in a file are counted`
