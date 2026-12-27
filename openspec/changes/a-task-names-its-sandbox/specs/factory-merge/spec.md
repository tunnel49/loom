## ADDED Requirements

### Requirement: The change is checked against the sandbox it was built in
When a pull request comes from a step that ran in a sandbox, the merge SHALL check the files it changes against that sandbox's
definition of the step.

#### Scenario: A pull request from a sandbox
- **WHEN** a pull request comes from the step `implement` in the sandbox `other`, and changes a file that `implement-other.yaml` allows and `implement.yaml` doesn't
- **THEN** the policy lets it through, and it is refused when the file is one that only `implement.yaml` allows
