# planning-issue-fields Specification

## Purpose

Says how a planning run keeps the org's issue fields, and the Capture issue type they serve, as `config/planning.json` declares them.

## Requirements

### Requirement: Declared issue fields exist as declared
A planning run SHALL make each issue field in `config/planning.json` exist on the org with its
declared data type, description, visibility and options (name, description, color, in order),
and a run after it SHALL show no change.

#### Scenario: A declared field is missing
- **WHEN** the config declares the Capture kind field and the org has no such field
- **THEN** the plan lists the field to create, Apply creates it with options Signal and Idea, and the next plan shows no change

#### Scenario: A declared field differs
- **WHEN** an option of a declared field has another description or color on GitHub than in the config
- **THEN** the plan lists the field to update, Apply sets it as declared, and the options already on GitHub keep their identity, so issues keep their values

#### Scenario: A declared option is missing
- **WHEN** the config declares an option the field on GitHub lacks
- **THEN** Apply adds the option and keeps the field's other options

### Requirement: Fields and options the config doesn't name are kept
A planning run SHALL report, and never delete, an issue field or an option of a declared field
that GitHub has and the config doesn't name.

#### Scenario: A field made by hand
- **WHEN** the org has an issue field the config doesn't name
- **THEN** the plan reports it as not in config/planning.json and Apply leaves it as it is

#### Scenario: An option added by hand
- **WHEN** a declared field on GitHub has an option the config doesn't name
- **THEN** the plan reports the option and Apply keeps it on the field

### Requirement: A field's data type is never changed
A planning run SHALL stop before changing anything when a declared field exists on GitHub with
another data type, since GitHub can't change it.

#### Scenario: A field of another type
- **WHEN** the org has a text field named Capture kind and the config declares it single select
- **THEN** the plan stops with a message naming the field and both data types, and nothing is changed

### Requirement: The Capture issue type exists
A planning run SHALL make the Capture issue type exist and be enabled.

#### Scenario: The org lacks Capture
- **WHEN** the org has no Capture issue type
- **THEN** Apply creates Capture, enabled, and the next plan shows no change

### Requirement: A field declared by name only is kept as it is
A planning run SHALL leave an issue field that the config names without a data type as GitHub
has it, and SHALL NOT report it or its options.

#### Scenario: GitHub's default fields
- **WHEN** the org has the Priority field with options the config doesn't list, and the config names Priority without a data type
- **THEN** the plan shows no change and no warning for Priority, and Apply leaves it as it is
