## ADDED Requirements

### Requirement: Issue types and fields are left alone
A planning run SHALL neither read nor write the organization's issue types and issue fields, since Tackler keeps them.

#### Scenario: Types and fields that loom doesn't know
- **WHEN** the org has an issue type that is turned off and an issue field, and neither is named in `config/planning.json`
- **THEN** the plan names neither, the run asks GitHub for no issue type or field, and Apply leaves both as they are

## REMOVED Requirements

### Requirement: Declared issue fields exist as declared
**Reason**: Tackler keeps the issue fields.
**Migration**: they are declared in Tackler's `config/github/issues.yaml`.

### Requirement: Fields and options the config doesn't name are kept
**Reason**: Tackler keeps the issue fields.
**Migration**: none; a planning run doesn't touch them.

### Requirement: A field's data type is never changed
**Reason**: Tackler keeps the issue fields.
**Migration**: none; a planning run doesn't touch them.

### Requirement: The Capture issue type exists
**Reason**: Tackler keeps the issue types.
**Migration**: it is declared in Tackler's `config/github/issues.yaml`.

### Requirement: A field declared by name only is kept as it is
**Reason**: Tackler keeps the issue fields.
**Migration**: none; a planning run doesn't touch them.
