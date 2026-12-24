## ADDED Requirements

### Requirement: A repository can have a short list
A repository on the list of factory repositories SHALL be able to have a short list of paths. Where it has one, the
workflow SHALL merge a pull request only when every path that it adds, changes, deletes or renames is on the short list,
at least one of them isn't a Markdown file, and the step's issue names an OpenSpec change that is in the commit the pull
request's commit sits on. This SHALL hold beside every other condition of this spec.

#### Scenario: Within the short list
- **WHEN** the short list holds `/internal/specrun/` and `/docs/design.md`, the pull request changes a Go file in that folder and that page, its issue names a change on `main`, and every other condition holds
- **THEN** the pull request is merged

#### Scenario: A file outside the short list
- **WHEN** the pull request also changes, or renames from or to, a file that isn't on the short list
- **THEN** nothing is merged, and the run page names each such file and says that a person has to approve it

#### Scenario: Text alone
- **WHEN** every file the pull request changes is on the short list and is a Markdown file
- **THEN** nothing is merged, and the run page says that a person has to approve a pull request that is text alone

#### Scenario: No approved change
- **WHEN** the step's issue names no change, or one that isn't in the commit the pull request's commit sits on
- **THEN** nothing is merged, and the run page says that a person has to approve it, since no change on `main` says what is wanted

#### Scenario: A repository without a short list
- **WHEN** the repository is on the list without a short list
- **THEN** none of this requirement's conditions are asked for

#### Scenario: A list that can't be read
- **WHEN** an entry on the list has no repository, a short list with nothing in it, or a field that isn't known
- **THEN** nothing is merged in any repository, and the run page says what is wrong with the list
