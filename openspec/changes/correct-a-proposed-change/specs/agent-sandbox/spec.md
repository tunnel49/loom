## MODIFIED Requirements

### Requirement: An issue can name the change to build
When an issue's text has a heading `## Change`, the first line under it SHALL name an OpenSpec change. Every step's
agent but those of `propose` and `discuss` SHALL then get its proposal, specs and task list from the step's commit, word
for word and each with its path, in place of the issue unless the step is given the discussion. When the commit lacks any
of them, the run SHALL stop before the agent starts. Without the heading, `correct` SHALL stop too, and the others get
the issue as it is.

#### Scenario: An issue that names a change
- **WHEN** a step that isn't given the discussion runs for an issue that names a change, and the commit holds that change and others
- **THEN** the model gets the step's instructions, and after them the change's proposal, specs and task list, and neither its design, another change nor the issue's title, text and comments

#### Scenario: A change that isn't in the commit
- **WHEN** a step other than `propose` and `discuss` runs for an issue whose `## Change` names a change that the commit lacks or holds only in part, or none, or the step `implement` runs for one that is archived
- **THEN** the prepare job fails, its log says what the issue names and what is missing, and nothing is uploaded
