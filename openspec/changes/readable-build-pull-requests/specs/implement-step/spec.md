## ADDED Requirements

### Requirement: The implement step's agent says what changes and why
The implement step's agent SHALL be asked, beside its report, for the title, the What and the Why of its pull request, written for
someone who has seen neither the code nor what it was asked to build. They SHALL tell what it really changed, and the What more than the
title. It SHALL be asked to make up no reason, to leave out or explain words that only someone who knows the code understands, to
name no issue, pull request, person or address, and to leave the three out when it changed no file.

#### Scenario: Told to say what changes and why
- **WHEN** the step `implement` runs for an issue that names a change, and for one that names none
- **THEN** both times its agent is told what the title, the What and the Why each have to say and for whom they are, that the What says more than the title, to go by what it really changed, also when it built only a part, to say so when no reason is given and make none up, which words to leave out or explain, what the three may not name, and to hand back its report alone when it changed no file
