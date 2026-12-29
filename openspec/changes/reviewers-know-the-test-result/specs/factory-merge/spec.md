## MODIFIED Requirements

### Requirement: The commit message on main is the workflow's own
Where the repository's `main` has no merge queue, the title on `main` SHALL be the first line of the message of the commit finalize
pushed, with the pull request's number after it. The text SHALL link the run and close the step's issue. Neither SHALL come from
the pull request's title or description. Where `main` has a merge queue, GitHub takes both from the pull request.

#### Scenario: An edited description
- **WHEN** `main` has no merge queue, and someone has changed the pull request's title, and its description to close another issue
- **THEN** the commit on `main` has the title finalize gave it, and its text closes the step's issue and names no other

#### Scenario: A commit that carries the result of its tests
- **WHEN** `main` has no merge queue, and the message of the commit finalize pushed has a title and, after it, the result of the tests
- **THEN** the title on `main` is that title with the pull request's number, and neither it nor the text holds anything of the result
