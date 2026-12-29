## MODIFIED Requirements

### Requirement: Every artifact is encrypted
Every artifact a step uploads SHALL be encrypted with a key no one outside the pipeline's trusted jobs can use; no key SHALL
be stored in GitHub. There are five exceptions. The one that names the pull request and commit SHALL hold nothing that isn't
public there. The one that counts a review's findings SHALL hold nothing of what they say. Those with a checked answer, checked
Tasks or an agent's reason SHALL hold only what is meant for public issues, and a comment's address.

#### Scenario: Downloading a run's artifacts
- **WHEN** anyone signed in to GitHub downloads a step's artifacts
- **THEN** none of them is plaintext but `pull-request`, which says only what is public on the pull request, `review`, which only counts findings, `answer`, which holds the checked answer and the address of a public comment, `tasks`, which holds the Story's cases, why it is turned down if it is, the checked Tasks and what is unclear, and `no-change`, which holds the reason why the step `propose` wrote nothing
