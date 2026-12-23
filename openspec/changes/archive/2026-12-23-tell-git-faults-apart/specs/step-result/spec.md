## ADDED Requirements

### Requirement: A fault of git's isn't blamed on the patch
When git can't work on the checkout of the step's commit, whatever the patch, the finalize job SHALL fail
with git's own message on the run page, and SHALL NOT say that the patch is rejected.

#### Scenario: A checkout git can't read
- **WHEN** the finalize job's checkout of the step's commit is one that git can't read
- **THEN** the job fails, and the run page holds git's own message and doesn't say that the patch is rejected
