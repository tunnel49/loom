# planning-project Specification

## Purpose

Says what a planning run does with the Weave project's own settings.

## Requirements

### Requirement: The project's settings and views are left alone
A planning run SHALL leave the title, short description, Status options and views of the
project it finds by its number as they are, and SHALL list no change for them, since Tackler
keeps them.

#### Scenario: Settings and views that loom doesn't know
- **WHEN** the project has another title, short description, Status options and views than loom ever set
- **THEN** the plan lists no change, and Apply leaves all four as they are
