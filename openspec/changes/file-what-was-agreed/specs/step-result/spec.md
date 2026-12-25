## ADDED Requirements

### Requirement: The issues that a step hands back are checked
When a step's result is issues, the finalize job SHALL check all of them before it gets a token that can write. It SHALL fail,
say on the run page what is wrong, and file none when one of them has the wrong form or can't be filed as it says, or when
there are more than 20. It SHALL push nothing and open no pull request. No line of an issue SHALL act as a workflow command.

#### Scenario: Issues that pass
- **WHEN** the step `refine` hands back a decision and a task that is blocked by it
- **THEN** the check passes, and the run page has the titles of both

#### Scenario: Issues in the wrong form
- **WHEN** what the act job handed back isn't such a list, lacks one of its four parts, or has an issue without a title or a text
- **THEN** the job fails, the run page says what is wrong, and nothing is filed

#### Scenario: Too many issues
- **WHEN** the step hands back 21 issues, of whatever kinds
- **THEN** the job fails, the run page says how many there are and how many are allowed, and nothing is filed

#### Scenario: One title twice
- **WHEN** two of the issues have the same title but for upper and lower case
- **THEN** the job fails, the run page names that title, and nothing is filed

#### Scenario: A change that isn't the task's own
- **WHEN** a task names a change that is no change's name, that another of the tasks names, or that the step's commit has in `openspec/changes/` or in its archive
- **THEN** the job fails, the run page names the task and the change, and nothing is filed

#### Scenario: A text that names a change
- **WHEN** the text of a story, a decision or a task has a line `## Change`
- **THEN** the job fails, the run page names that issue, and nothing is filed

#### Scenario: A task that can't be unblocked
- **WHEN** a task is blocked by a title that none of the issues has, by one of the stories, by itself, or by a task that it blocks itself, directly or through others
- **THEN** the job fails, the run page names the task and what blocks it, and nothing is filed

#### Scenario: An issue that holds a workflow command
- **WHEN** a title or a line of what was left is a GitHub workflow command
- **THEN** the run page shows it, and the command doesn't act

### Requirement: What a step found settled is filed in loom
Once the issues have passed the check, the finalize job SHALL file each in loom as the App: a story with the type Story, a task
with Task, and a decision with Proposal. Each text SHALL begin with a link to the issue it came from, hold the agent's text word
for word and end with a link to the run. A task's SHALL name its change under `## Change`. From an idea, only stories SHALL be
filed. The issue they came from SHALL keep its text and stay open.

#### Scenario: A Story becomes a decision and a Task
- **WHEN** the step `refine` ran on Story 9 of loom's and handed back the decision "Where counts are kept" and the task "Count words" with the change `count-words`
- **THEN** loom has an issue of the type Proposal and one of the type Task with these titles, both texts begin with a link to loom#9 and hold what the agent wrote and a link to the run, and issue 9 is open with the text it had

#### Scenario: The change that a filed Task names
- **WHEN** the step `propose` reads the text of a Task that was filed with the change `count-words`
- **THEN** the change it finds there is `count-words`

#### Scenario: An idea becomes Stories
- **WHEN** the step ran on an idea and handed back two stories
- **THEN** loom has two issues of the type Story, each of which links the idea

#### Scenario: A task from an idea
- **WHEN** the step ran on an idea and handed back a story and a task
- **THEN** the job fails, the run page says that an idea gives only Stories, and nothing is filed

### Requirement: A filed issue is linked to what it belongs to
A Task and a decision SHALL be sub-issues of the Story they came from. A Story SHALL only link where it came from, and be no
sub-issue. A Task SHALL be blocked by each issue that it names: one that was handed back with it, or one of loom's that is there
already. What blocks a Task SHALL be filed before it.

#### Scenario: A Task that rests on a decision
- **WHEN** the step ran on Story 9 and handed back a task that is blocked by a decision and by another task, both handed back with it
- **THEN** all three are sub-issues of 9, the Task was filed last and is blocked by the other two

#### Scenario: A Task that rests on an issue that is there
- **WHEN** the step handed back a task that is blocked by `#455`, an issue of loom's
- **THEN** the filed Task is blocked by issue 455

#### Scenario: A number that is no issue
- **WHEN** a task is blocked by a number that loom has no issue of, or that is a pull request
- **THEN** the job fails, the run page names the task and the number, and nothing is filed

#### Scenario: A Story from a Story
- **WHEN** the step ran on Story 9 and handed back a story
- **THEN** the filed Story links loom#9, and 9 has no new sub-issue

### Requirement: What is filed already isn't filed again
The finalize job SHALL NOT file an issue when one of loom's that is a sub-issue of the step's issue or links it, open or closed,
has the same title but for upper and lower case, or names the same change. It SHALL leave the one that is there as it is and name
it on the run page. A task that is blocked by such an issue's title SHALL be blocked by the one that is there.

#### Scenario: The same issues again
- **WHEN** the job files a decision and a task of Story 9, and then runs once more with the same result
- **THEN** loom has each of them once, and the second run page names both as filed already

#### Scenario: One that is closed
- **WHEN** the step hands back a story whose title a closed issue has that links the step's issue
- **THEN** it isn't filed, and the closed one stays closed

#### Scenario: Another title for the same change
- **WHEN** the step hands back a task with the change `count-words`, and a sub-issue of the step's issue with another title names that change
- **THEN** the task isn't filed, and the run page names the sub-issue

#### Scenario: Blocked by one that is there
- **WHEN** the step hands back a decision whose title a sub-issue 455 of the step's issue has, and a task that is blocked by that decision
- **THEN** only the task is filed, and it is blocked by issue 455

#### Scenario: GitHub refuses to say what is there
- **WHEN** GitHub refuses the step's issue, its sub-issues or its timeline
- **THEN** the job fails, the run page holds GitHub's own message, and nothing is filed

### Requirement: Filing stops when GitHub refuses
The finalize job SHALL file the issues one after the other, each with its links before the next. When GitHub refuses an issue or
a link, or files an issue without its type, the job SHALL file no other and fail. The run page SHALL then hold GitHub's own
message if there is one, link the issues that were filed, and name what is missing on the last of them and those that weren't filed.

#### Scenario: GitHub refuses an issue
- **WHEN** GitHub files the first of three issues and refuses the second
- **THEN** the job fails, loom has the first with its links, and the run page links it, holds GitHub's message and names the other two as not filed

#### Scenario: GitHub refuses a link
- **WHEN** GitHub files a task and refuses to make it a sub-issue, or to have it blocked
- **THEN** the job fails, no other issue is filed, and the run page links the task and names the link that it lacks

#### Scenario: GitHub drops the type
- **WHEN** GitHub files an issue and answers that it has no type
- **THEN** the job fails, no other issue is filed, and the run page links the issue and says which type it lacks

### Requirement: The run page says what was filed and what was left
When the finalize job has filed a step's issues, the run page SHALL link each of them with its title, and hold all that the agent
said it left. When there was nothing to file, the job SHALL succeed and the run page SHALL say so.

#### Scenario: Some of it is filed
- **WHEN** the step handed back two tasks and one thing it left, and both tasks were filed
- **THEN** the run page links both with their titles, and says what was left

#### Scenario: Nothing to file
- **WHEN** the step handed back no issue and one thing it left
- **THEN** the job succeeds, nothing is filed, and the run page says so and what was left
