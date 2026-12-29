# active-tasks Specification

## Purpose

How a Task with the label `loom:active` gets from its change to its code: which phase the flow `task` starts, and when it
starts none.

## Requirements

### Requirement: An active Task gets the phase that is due
The flow `task` SHALL find out which phase of its Task is due and do that one and no other. Building is due when the change
that the Task names is on `main` and no open issue blocks the Task. Writing the change is due when it is neither on `main`
nor in the archive there. The flow SHALL end as the flow of that phase does, with the same links.

#### Scenario: The change isn't written yet
- **WHEN** the flow `task` is started for an active Task in loom-e2e whose change isn't on `main`
- **THEN** one run of the step `propose` is started for that Task, and the flow ends with links to that run and its pull request

#### Scenario: The change is approved
- **WHEN** the flow `task` is started for an active Task whose change is on `main`
- **THEN** the change is built as the flow `build` does it, and no run of the step `propose` is started

#### Scenario: A blocked Task without a change
- **WHEN** the change of an active Task isn't on `main`, and an open issue blocks the Task
- **THEN** a run of the step `propose` is started all the same

### Requirement: When nothing is due, nothing is started
The flow SHALL start no step when the issue is closed, lacks the label `loom:active` or isn't a Task, when a pull request
that the factory opened for either phase of it is open, when only blocked work is left, or when its change is in the archive.
It SHALL then succeed and say why nothing was due, with a link to the pull request or the issues it waits for.

#### Scenario: An issue without the label
- **WHEN** the flow `task` is started for a Task that doesn't have the label `loom:active`
- **THEN** no step is started, and the flow succeeds and says that the Task isn't active

#### Scenario: Another type of issue
- **WHEN** the flow `task` is started for a Story that has the label
- **THEN** no step is started, and the flow succeeds and says that it works on Tasks only

#### Scenario: The change waits for approval
- **WHEN** the pull request with the change of an active Task is open
- **THEN** no step is started, and the flow succeeds with a link to that pull request

#### Scenario: The change is approved and the Task is blocked
- **WHEN** the change of an active Task is on `main`, and issue 9 blocks the Task and is open
- **THEN** no step is started, and the flow succeeds and links issue 9

#### Scenario: The blocking issue is closed
- **WHEN** the change of an active Task is on `main`, and the only issue that blocks the Task is closed
- **THEN** the change is built

#### Scenario: The change is built already
- **WHEN** the change of an active Task is in the archive on `main`
- **THEN** no step is started, and the flow succeeds and says that the change is built

### Requirement: What the flow can't tell stops it
The flow SHALL fail and start no step when the Task names no change, or when GitHub doesn't tell what the flow has to know.

#### Scenario: A Task that names no change
- **WHEN** the flow `task` is started for an active Task whose text has no heading `## Change`
- **THEN** no step is started, and the flow fails and says that the Task names no change

#### Scenario: GitHub doesn't answer
- **WHEN** GitHub keeps refusing to say which pull requests are open
- **THEN** no step is started, and the flow fails with GitHub's own message

### Requirement: Only a Task that came out of a Story is started
For a Task in loom, the flows `task`, `propose` and `build` SHALL start a step only when the flow `split` filed the Task, when somebody on the
list in loom's settings did, or when it was filed before the time set there. Otherwise, and when the setting can't be read, they SHALL start
no step, and SHALL fail and say why. They SHALL not look at who filed a Task in another repository.

#### Scenario: A Task that the factory made from a Story
- **WHEN** one of the three flows is started for a Task in loom that the flow `split` filed, and the list is empty
- **THEN** the flow goes on as it would have without this rule

#### Scenario: A Task that a session filed
- **WHEN** one of the three flows is started for a Task in loom that `a-user` filed after the time in the setting, and the list is empty
- **THEN** no step is started, and the flow fails, names `a-user` and says that the work needs a Story

#### Scenario: A Task from before
- **WHEN** the flow `task` is started for an active Task in loom that `a-user` filed before the time in the setting
- **THEN** the flow goes on as it would have without this rule

#### Scenario: Somebody on the list
- **WHEN** the flow `task` is started for an active Task in loom that `a-user` filed after the time in the setting, and `a-user` is on the list
- **THEN** the flow goes on as it would have without this rule

#### Scenario: A Task in another repository
- **WHEN** the flow `task` is started for an active Task in loom-e2e that `a-user` filed after the time in the setting
- **THEN** the flow goes on as it would have without this rule

#### Scenario: The setting can't be read
- **WHEN** the setting lacks the time, and one of the three flows is started for a Task in loom
- **THEN** no step is started, and the flow fails and names the file
