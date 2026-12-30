# signed-builds Specification

## Purpose

Which Tasks the factory builds only with a signed approval, how a build without one ends, and what the comment on a Task says of it.

## Requirements

### Requirement: Building, correcting and reviewing need a signed Task
Unless its repository's own catalogue says that its Tasks need no signature, a Step's agent SHALL start only when the Step's Task has a signed copy
that counts: `approve-task.yaml` on loom's `main` signed it, and an admin or a maintainer approved it. Otherwise the job `prepare` SHALL fail with
the message of the action `signed-task`. Only the Steps `propose`, `record`, `discuss`, `split` and `trial` SHALL need no copy, whatever the
catalogue says.

#### Scenario: A Step for a Task that nobody approved
- **WHEN** the Step `implement`, `fix` or `review` is started for dialekt#94, which nobody has approved
- **THEN** its job `prepare` fails with the action's message that tunnel49/dialekt#94 isn't signed, nothing is uploaded, and no agent starts

#### Scenario: A Step for an approved Task
- **WHEN** one of these Steps is started for a dialekt Task whose signed copy counts
- **THEN** the Step goes on as it would have without this rule

#### Scenario: A copy that doesn't count
- **WHEN** the action refuses the only signed copy of a dialekt Task, since another workflow or another branch signed it, or since who approved it is neither an admin nor a maintainer
- **THEN** the job `prepare` fails with the action's message, and no agent starts

#### Scenario: The Task was edited after its approval
- **WHEN** someone with Write in loom ticks a box or adds a link on an approved dialekt Task, and the Step `implement` is then started for it
- **THEN** the Step goes on as it would have without the edit

#### Scenario: A Step that needs no signature
- **WHEN** the Step `propose`, `record`, `discuss` or `split`, or the flow of that name, is started for a dialekt issue that has no signed copy, or a push starts `trial`
- **THEN** it goes on as it would have without this rule, and no catalogue is read

#### Scenario: A Step that is added later
- **WHEN** loom gets a new Step `review-two`, and it is started for a dialekt Task that nobody has approved
- **THEN** its job `prepare` fails with the action's message, and no agent starts

### Requirement: The page of a build's run says why it didn't start
For a Task that needs a signed copy and has none that counts, the run of the form SHALL fail for the flows `build`, `fix` and `review` before
anything is started in Temporal, with the action's own message on its page. The flow `task` SHALL start all the same, since a design may be due,
which needs no signature. When a build is due, it SHALL end as its step does, with that message on the page.

#### Scenario: A build of a Task that nobody approved
- **WHEN** the flow `build`, `fix` or `review` is started from the form for dialekt#94, which nobody has approved
- **THEN** the run fails, its page has the action's message that tunnel49/dialekt#94 isn't signed, and neither a flow nor a sandbox run is started

#### Scenario: The flow task finds that a build is due
- **WHEN** the flow `task` is started for an active dialekt Task that nobody has approved, and its change is on `main`
- **THEN** the run of its step `implement` fails before the agent starts, and the flow fails with the action's message and a link to that run on its page

#### Scenario: The flow task finds that the design is due
- **WHEN** the flow `task` is started for an active dialekt Task that nobody has approved, and its change isn't written yet
- **THEN** the step `propose` runs, and the flow ends as it would have without this rule

### Requirement: A repository's own catalogue says that its Tasks need no signature
A Task SHALL need no signed copy only when the file `catalog-info.yaml`, in the root of its repository's `main` on GitHub, holds a `Location` with
exactly the repository's name and the label `tunnel49.net/unsigned-tasks` with the value `allowed`. The job that runs a flow and the job `prepare` of
a Step SHALL each read the file as it is at that time, before they sign in to Google Cloud, and never from the commit that is built.

#### Scenario: The label allows it
- **WHEN** the flow `build` or the Step `implement` is started for a Task in loom-e2e without a signed copy, and loom-e2e's catalogue has the label with `allowed`
- **THEN** it goes on as it would have without the rule on signed Tasks, nothing looks for a signed copy, and the page gives no reason for one

#### Scenario: The label has another value
- **WHEN** the label's value is `Allowed`, `true`, `no` or empty, and a build is started for a Task there without a signed copy
- **THEN** the run fails with the action's message, and no agent starts

#### Scenario: There is no label
- **WHEN** the catalogue has no labels, or only others, and a build is started for a Task there without a signed copy
- **THEN** the run fails with the action's message, and no agent starts

#### Scenario: There is no catalogue
- **WHEN** the repository's `main` has no `catalog-info.yaml` in its root, and a build is started for a Task there without a signed copy
- **THEN** the run fails with the action's message, and no agent starts

#### Scenario: The catalogue of another repository
- **WHEN** the catalogue has the label with `allowed`, but is a `Location` named `loom-e2e` in the repository `new`, or a `Component`, or the build was started for `Loom-e2e`
- **THEN** a build there of a Task without a signed copy fails with the action's message, and no agent starts

#### Scenario: The commit has another catalogue than main
- **WHEN** the Step `review` is started for a Task without a signed copy, on a commit whose catalogue has the label with `allowed`, while the one on `main` lacks it
- **THEN** its job `prepare` fails with the action's message, and where only the one on `main` has the label, the Step goes on

#### Scenario: The label is taken back
- **WHEN** the label is taken off on `main` after a Step went on because of it, and the next Step is started for the same Task, which has no signed copy
- **THEN** that Step's job `prepare` fails with the action's message, and no agent starts

### Requirement: The run says why its Task needs a signature
When a Task needs a signed copy, the job that read the catalogue SHALL say on its run's page, whether or not there is such a copy, which of these
is the reason: the catalogue is missing, it can't be read, it isn't a `Location` with the repository's name, the label is missing, or the label has
another value. It SHALL say so in a notice, or in a warning when the catalogue can't be read, and never in an error.

#### Scenario: Each reason
- **WHEN** the flow `build` or the Step `implement` is started for a Task without a signed copy, and one of these reasons holds
- **THEN** the page of its run has that reason and no other, and the action's message that the Task isn't signed

#### Scenario: The Task is approved
- **WHEN** a build runs for an approved dialekt Task, and dialekt's catalogue has no label
- **THEN** the page has a notice that the label is missing, and the build goes on

### Requirement: A catalogue that can't be read asks for an approval
When GitHub refuses to give the catalogue or hasn't given it after a minute, or when the file isn't valid YAML, the Task SHALL need a signed copy, and
the job SHALL NOT fail for that alone.

#### Scenario: Unreadable, and the Task is approved
- **WHEN** the catalogue can't be read for one of these causes, and a build is started for a Task there whose signed copy counts
- **THEN** the build goes on with that copy, and its page has a warning that says that the catalogue couldn't be read and what went wrong

#### Scenario: Unreadable, and nobody approved the Task
- **WHEN** the catalogue of loom-e2e can't be read, and a build is started for a Task there without a signed copy
- **THEN** the run fails with the action's message, its page has that warning too, and no agent starts

### Requirement: Both jobs of a build have the signed copy
When a Task needs a signed copy and has one that counts, the job that runs the flow `build`, `fix`, `review` or `task`, and the job `prepare` of a
Step that needs the copy, SHALL each have it from the action `signed-task`: later steps of the job SHALL be able to read the title, the text and the
artifact `Change` that were approved. Where the Task needs none, they SHALL be able to tell that there is no copy.

#### Scenario: The Task was edited since
- **WHEN** a dialekt Task was approved and its title and text were edited after that, and a build of it runs
- **THEN** a later step of each of the two jobs reads the title and the text that were approved, and not the edited ones

#### Scenario: No copy where none is needed
- **WHEN** a build runs for a Task in loom-e2e, whose catalogue has the label with `allowed`
- **THEN** a later step of each of the two jobs finds no path of a signed copy, and the job goes on

### Requirement: The comment on a Task says what its approval does
The comment that `approve-task.yaml` keeps on a Task SHALL say that a build goes by the last approval, also after the title or the text was edited,
and that what was edited isn't approved until somebody approves the Task again. It SHALL NOT say that an approval ends with an edit, or that the Task
can't be built until there is a new one.

#### Scenario: The comment on an approved Task
- **WHEN** a Task has just been approved and signed
- **THEN** its comment says who approved it, and that a build goes by this approval also after an edit

#### Scenario: The comment after an edit
- **WHEN** the title or the text of an approved Task is edited
- **THEN** its comment links the last approval, says that a build still goes by that one, and says how to approve the edited Task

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
