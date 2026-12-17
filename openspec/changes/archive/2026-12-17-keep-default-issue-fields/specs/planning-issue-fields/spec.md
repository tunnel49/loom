## ADDED Requirements

### Requirement: A field declared by name only is kept as it is
A planning run SHALL leave an issue field that the config names without a data type as GitHub
has it, and SHALL NOT report it or its options.

#### Scenario: GitHub's default fields
- **WHEN** the org has the Priority field with options the config doesn't list, and the config names Priority without a data type
- **THEN** the plan shows no change and no warning for Priority, and Apply leaves it as it is
