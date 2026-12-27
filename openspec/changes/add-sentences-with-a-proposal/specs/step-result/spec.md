## MODIFIED Requirements

### Requirement: A proposal's pull request holds one change
A patch of the step `propose` SHALL pass only when it changes files in the folder of one change, directly under
`openspec/changes/`, whose name is a change's name. Beside that it SHALL be able to add lines to
`openspec/specs/glossary.md`, where every line that was there SHALL stay as it was. It SHALL change nothing else.

#### Scenario: Two changes at once
- **WHEN** the step `propose` hands back a patch that adds the changes `count-words` and `count-lines`
- **THEN** the finalize job fails, no pull request is opened, and the run page names both

#### Scenario: A change in the archive
- **WHEN** the step `propose` hands back a patch that changes a file under `openspec/changes/archive/`
- **THEN** the finalize job fails, no pull request is opened, and the run page names the file

#### Scenario: A change with a new sentence
- **WHEN** the step `propose` hands back a patch that adds the change `count-words`, and a line between two lines of `openspec/specs/glossary.md`
- **THEN** the pull request holds both

#### Scenario: An old sentence is changed
- **WHEN** the step `propose` hands back a patch that adds the change `count-words`, and changes or removes a line of `openspec/specs/glossary.md`, or deletes that file
- **THEN** the finalize job fails, no pull request is opened, and the run page says that lines can only be added to the glossary

#### Scenario: A new sentence and no change
- **WHEN** the step `propose` hands back a patch that only adds a line to `openspec/specs/glossary.md`
- **THEN** the finalize job fails, no pull request is opened, and the run page says that the patch holds no change
