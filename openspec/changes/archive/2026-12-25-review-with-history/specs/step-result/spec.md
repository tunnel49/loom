## MODIFIED Requirements

### Requirement: Findings are checked and shown
When a step's result is findings, the finalize job SHALL check their form, and SHALL show on the run page how many
there are of each weight, each one that weighs `block` or `soon`, and whether the agent was given the Task's discussion.
It SHALL fail when the form is wrong. It SHALL get no token that can write to a repository's code, push nothing and open no
pull request, whether the step works on an issue or not. No line of a finding SHALL act as a workflow command.

#### Scenario: Findings on the run page
- **WHEN** a review of a loom-e2e commit hands back one finding of each weight
- **THEN** the job passes, and the run page counts all three and shows the place and text of `block` and `soon`

#### Scenario: Nothing found
- **WHEN** a review hands back an empty list
- **THEN** the job passes, and the run page says that the review found nothing

#### Scenario: What the reviewer was given
- **WHEN** a review by a step that asks for the discussion and one by a step that doesn't have each passed, with findings or without
- **THEN** the first's run page says that the reviewer had the Task's discussion, and the second's that it had not

#### Scenario: Findings in the wrong form
- **WHEN** what the act job handed back isn't a list of findings, or one of them lacks its place or has another weight
- **THEN** the job fails, and the run page says what is wrong

#### Scenario: A finding that holds a workflow command
- **WHEN** a finding's text holds a line that is a GitHub workflow command
- **THEN** the run page shows the line, and the command doesn't act

#### Scenario: The token for the comment
- **WHEN** a review's findings have passed the check
- **THEN** the App's token that the job gets can write to the pull requests of the reviewed repository and to nothing else

### Requirement: A run hands on what its review counted
A run whose result is findings SHALL hand on, for a later workflow, the step, the commit it reviewed, whether its agent
was given the Task's discussion, and how many findings there are of each weight, as the run's artifact `review`.

#### Scenario: A review that is done
- **WHEN** the finalize job has passed the findings of the step `review-with-history`
- **THEN** the run's artifact `review` names the step, the commit, that the discussion was given, and the number of `block`, `soon` and `note` findings, and holds none of their text
