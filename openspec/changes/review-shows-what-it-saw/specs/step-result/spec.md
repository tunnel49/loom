## ADDED Requirements

### Requirement: A review says which changes its agent wasn't shown
For a step whose result is findings, the run page SHALL name each file that the reviewed commit changes and whose change
the agent wasn't shown whole. A file's change counts as shown when every line of its part of `change.diff` was in what the
agent's tools gave back, in one answer or several. What the agent itself says about its reading SHALL NOT count. A file
that wasn't shown SHALL NOT make the job fail.

#### Scenario: The whole change was read
- **WHEN** the reviewed commit changes two files, and the agent has read all of `change.diff`
- **THEN** the run page says that the agent was shown the change of every file

#### Scenario: Nothing was read
- **WHEN** the agent hands back an empty list without using a tool
- **THEN** the job passes, and the run page names both files as not shown

#### Scenario: A part was cut
- **WHEN** what the agent's tools gave back ends in the middle of the second file's change
- **THEN** the run page names the second file as not shown, and not the first

#### Scenario: Read in pieces
- **WHEN** the agent reads `change.diff` in two parts, with line numbers in front of the lines
- **THEN** the run page says that the agent was shown the change of every file

#### Scenario: The agent only says so
- **WHEN** the agent used no tool, and a message or a finding of its own holds the text of the change
- **THEN** the run page names both files as not shown

#### Scenario: A file named like a workflow command
- **WHEN** a file that wasn't shown has a name that holds a GitHub workflow command
- **THEN** the run page shows the name, and the command doesn't act

## MODIFIED Requirements

### Requirement: A run hands on what its review counted
A run whose result is findings SHALL hand on, for a later workflow, the step, the commit it reviewed, how many findings
there are of each weight, and the changed files whose change its agent wasn't shown, as the run's artifact `review`.

#### Scenario: A review that is done
- **WHEN** the finalize job has passed the findings of the step `review`, whose agent wasn't shown the change of one file
- **THEN** the run's artifact `review` names the step, the commit, the number of `block`, `soon` and `note` findings and that file, and holds none of the findings' text
