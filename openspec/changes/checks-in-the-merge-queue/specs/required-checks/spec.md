## ADDED Requirements

### Requirement: The required checks answer the merge queue
The checks that a pull request to loom's `main` requires, `ci` and `pr-title`, SHALL also run when GitHub's
merge queue asks for them. `ci` SHALL check the commit that the queue is about to merge as it checks a pull
request. `pr-title` SHALL pass there without checking a title or description. The checks of one queued commit
SHALL NOT cancel those of another.

#### Scenario: A pull request in the queue
- **WHEN** the merge queue asks for the checks of a commit it is about to merge
- **THEN** `ci` runs every step on that commit that it runs on a pull request
- **AND** `pr-title` passes, and says that the title was checked on the pull request

#### Scenario: Two pull requests in the queue
- **WHEN** the merge queue asks for the checks of a second commit while those of the first are running
- **THEN** both run to their end

#### Scenario: A pull request outside the queue
- **WHEN** a pull request's title doesn't follow the conventions
- **THEN** `pr-title` fails on the pull request, as before
