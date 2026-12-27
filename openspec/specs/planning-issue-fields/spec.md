# planning-issue-fields Specification

## Purpose

Says that a planning run has nothing to do with the organization's issue types and issue fields, which Tackler keeps.

## Requirements

### Requirement: Issue types and fields are left alone
A planning run SHALL neither read nor write the organization's issue types and issue fields, since Tackler keeps them.

#### Scenario: Types and fields that loom doesn't know
- **WHEN** the org has an issue type that is turned off and an issue field, and neither is named in `config/planning.json`
- **THEN** the plan names neither, the run asks GitHub for no issue type or field, and Apply leaves both as they are
