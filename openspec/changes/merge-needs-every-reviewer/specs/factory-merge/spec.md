## ADDED Requirements

### Requirement: A repository can name the reviewers it needs
A repository on the list of factory repositories SHALL be able to name the reviewing steps it needs. Where it does, the
workflow SHALL merge a pull request only when each of them has a result for the commit the run handed on, from a sandbox
run on loom's `main` that was started on request and ended in success. Every result of theirs for that commit SHALL have
no `block` and no `soon` finding, and no changed file that the agent wasn't shown. A `note` SHALL stop nothing. This SHALL
hold beside every other condition of this spec.

#### Scenario: Every reviewer found nothing
- **WHEN** the repository needs `review` and `review-with-history`, both have reviewed the commit, were shown every file and found one `note` at most, and every other condition holds
- **THEN** the pull request is merged

#### Scenario: A reviewer is missing
- **WHEN** one of the two has no result for the commit, or only one for another commit
- **THEN** nothing is merged, and the run page names the reviewer that is missing

#### Scenario: Something to fix
- **WHEN** a reviewer found something to `block` or to fix `soon`
- **THEN** nothing is merged, and the run page says how many of each there are and links that review's run

#### Scenario: A file the agent wasn't shown
- **WHEN** a review found nothing, and names a changed file that its agent wasn't shown
- **THEN** nothing is merged, and the run page names the file and links that review's run

#### Scenario: Reviewed twice
- **WHEN** a reviewer has two results for the commit, and only the older one holds a `block`
- **THEN** nothing is merged, and the run page links the older one's run

#### Scenario: A result from somewhere else
- **WHEN** the only result for the commit is from a run of another workflow, or of `sandbox.yaml` at a commit that isn't on `main`
- **THEN** nothing is merged, and the run page names the reviewer that is missing

#### Scenario: No reviewers named
- **WHEN** the repository's entry names no reviewers
- **THEN** none of this requirement's conditions are asked for
