## ADDED Requirements

### Requirement: A step can be given loom's conventions on issues
A step's definition SHALL be able to ask for loom's conventions on issues. Its agent SHALL then get, right after the step's
instructions, the section "Issues" of `docs/conventions.md` on loom's `main`, whole and word for word, and no other section
of it, whichever repository the step works on. When there is no such section, the step SHALL fail before the agent starts. A
step whose definition doesn't ask SHALL get none of it.

#### Scenario: One of loom's own issues
- **WHEN** a step that asks for the conventions runs for an issue in loom, on a commit whose `docs/conventions.md` differs from the one on loom's `main`
- **THEN** the model gets the step's instructions, after them the section "Issues" as loom's `main` has it, then the text of `FACTORY.md` if the step opens it, and last the issue, and its message holds neither the commit's wording nor any other section of the file

#### Scenario: A repository without the conventions
- **WHEN** a step that asks for the conventions runs for an issue in another repository than loom, which has no `docs/conventions.md`
- **THEN** the model gets the section "Issues" as loom's `main` has it, word for word

#### Scenario: The conventions change
- **WHEN** the text of the section "Issues" has changed on loom's `main` since a step's last run, and no other file there has
- **THEN** the model gets the new text in the step's next run, and not the old one

#### Scenario: A step that doesn't ask for the conventions
- **WHEN** a step whose definition doesn't ask for the conventions runs for an issue
- **THEN** the model's message holds nothing of `docs/conventions.md`

#### Scenario: No conventions to give
- **WHEN** a step that asks for the conventions runs, and loom's `main` has no `docs/conventions.md`, or one without a section "Issues"
- **THEN** the run fails before the agent starts, its log says what is missing, and no result is handed back
