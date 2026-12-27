## MODIFIED Requirements

### Requirement: The pull request follows the conventions
The pull request's title, its description and the commit message SHALL come from fixed templates, the
issue's title and the reason that the built change's proposal gives, and SHALL follow `docs/conventions.md`. They
SHALL hold no text from the agent, but for the title, the What and the Why that the agents of the steps `propose` and `record`
hand back for them.

#### Scenario: The repo's check of the title and description
- **WHEN** loom's check `pr-title` runs on a pull request that finalize opened
- **THEN** it passes

#### Scenario: A long issue title
- **WHEN** the step `implement` ran on an issue whose title doesn't fit a pull request title of 60 characters
- **THEN** the pull request's title is cut after a whole word, ends in `…` and has at most 60 characters

### Requirement: A proposal's pull request leaves its Task open
The pull request of the step `propose` SHALL refer to its Task without closing it. Its description SHALL say that merging it
approves the change to be built.

#### Scenario: A Task gets a proposal
- **WHEN** the step `propose` ran on issue 7 of loom-e2e, "Count words", its agent handed back the title `words in a file are counted`, and its patch passed
- **THEN** loom-e2e has a pull request from `propose/7-count-words` to `main` with the title `docs: words in a file are counted`, whose description says that merging it approves the change to be built and whose last line is `Refs tunnel49/loom-e2e#7`, and nothing in its title, description or commit message closes issue 7

#### Scenario: The repo's check of a proposal
- **WHEN** loom's check `pr-title` runs on a pull request that the step `propose` opened for a Task whose title has 70 characters, with a title of 54 characters from its agent
- **THEN** it passes, and the title is `docs: ` and those 54 characters

### Requirement: A record's pull request makes the decision
The pull request of the step `record` SHALL close its issue. Its description SHALL say that merging it makes the decision.

#### Scenario: An issue gets a record
- **WHEN** the step `record` ran on issue 9 of loom-e2e, "Where counts are kept", its agent handed back the title `counts are kept in one table`, and its patch passed
- **THEN** loom-e2e has a pull request from `record/9-where-counts-are-kept` to `main` with the title `docs: counts are kept in one table`, whose description says that merging it makes the decision and whose last line is `Closes tunnel49/loom-e2e#9`

#### Scenario: The repo's check of a record
- **WHEN** loom's check `pr-title` runs on a pull request that the step `record` opened for an issue whose title has 70 characters, with a title of 54 characters from its agent
- **THEN** it passes, and the title is `docs: ` and those 54 characters

## ADDED Requirements

### Requirement: The pull request of a design or a record says what and why
The title of a pull request that the step `propose` or `record` opens SHALL be `docs: ` and the title that its agent handed back,
never cut. It SHALL begin in lower case, but for a first word such as HTTP or GitHub, and end without a full stop. The What and the Why SHALL
each begin with the agent's, as one paragraph. In the Why, a paragraph SHALL follow that links the issue and says what merging does.

#### Scenario: A design's What and Why
- **WHEN** the step `propose` ran on issue 7 of loom-e2e, and its agent handed back a What, a Why and a change that has a `design.md`
- **THEN** the description has under `## What` the agent's What and then the link to the design's page, and under `## Why` the agent's Why and then the paragraph that links issue 7 and says that merging approves the change

#### Scenario: A record's What and Why
- **WHEN** the step `record` ran on issue 9 of loom-e2e, and its agent handed back a What and a Why
- **THEN** the description has under `## What` the agent's What, and under `## Why` the agent's Why and then the paragraph that links issue 9 and says that merging makes the decision

#### Scenario: A title written as a sentence
- **WHEN** the agent hands back the title `Words in a file are counted.`
- **THEN** the pull request's title is `docs: words in a file are counted`

#### Scenario: A text of several lines
- **WHEN** the agent's What holds a blank line, a line `## Why`, a line `---` and a last line `BREAKING CHANGE: all of it`
- **THEN** all of it is one paragraph under `## What`, no line of the description is `---`, its last paragraph is the template's footer alone, and loom's check `pr-title` passes

### Requirement: No pull request without a title, a What and a Why that fit
When the agent of the step `propose` or `record` changed files, the step SHALL fail if the title, the What or the Why is missing or
empty, if the title has more than 60 characters with `docs: `, or if the title would close or mention an issue, a pull request or a
person, or keep ci from starting. Nothing SHALL be pushed then, no pull request SHALL be opened, and the run page SHALL say what is wrong.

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
The agent of the step `propose` or `record` SHALL be held, while it still runs, to a title of 1 to 54 characters without `#` and
`@`, and to a What and a Why that aren't empty. A text that breaks this SHALL be given back to the agent with the reason, and
SHALL NOT end the step before the agent has tried 20 times.

#### Scenario: What the agent is held to
- **WHEN** the step `propose` or `record` starts its agent
- **THEN** the form that the agent has to hand its texts back in takes a title of 54 characters, and takes none of 55 characters, no empty one and none that holds `#` or `@`, and the agent has 20 tries

### Requirement: An agent's What and Why act on nothing
What an agent wrote in the What and the Why SHALL be text and nothing else, both in the description, which GitHub reads as Markdown,
and in the commit message, which it reads as it is written. It SHALL close and mention no issue, pull request or person, and add no
link, image, heading, HTML or footer, and SHALL NOT keep ci from starting. A person SHALL still be able to read every word of it in both.

#### Scenario: A What and a Why that try to act
- **WHEN** the agent's What or Why holds `Closes #1`, `Fixes tunnel49/loom#1`, `resolves GH-1`, `tunnel49/loom/issues/1`, an issue's address with `https://` and one with `www.`, `@octocat`, `&#35;1`, `\#1`, `GH\-1`, `&#64;octocat`, `[skip ci]`, an image link and the beginning of an HTML comment
- **THEN** every word is still there to read, and outside the template's own text the description holds no reference, mention, address, image or HTML, and nothing that keeps ci from starting, whether it is read as Markdown or as it is written
