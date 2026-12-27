## ADDED Requirements

### Requirement: Tasks are checked, shown and handed on
When a step's result is Tasks, the finalize job SHALL check their form, show them and what is unclear on the run page, and hand
both on as the run's artifact `tasks`. It SHALL fail and hand on nothing when the form is wrong. It SHALL get no token that can
write to a repository, and SHALL file nothing itself.

#### Scenario: Tasks and a question
- **WHEN** the step `split` hands back two Tasks, the second after the first, and a question with a suggestion
- **THEN** the job passes, the run page shows the two titles with their changes and the question, the artifact `tasks` holds all of it word for word, and the job doesn't sign in as the App

#### Scenario: Two empty lists
- **WHEN** the step hands back no Task and nothing unclear
- **THEN** the job passes, the run page says that there is nothing to file, and the artifact holds two empty lists

#### Scenario: Tasks in the wrong form
- **WHEN** the step hands back six Tasks, a Task that lacks a part or whose list of what must hold or of when it is done is empty, a title of two lines or of more than 256 characters, a change that OpenSpec wouldn't name so or that is `archive`, two Tasks with the same change, a Task that comes after itself or after a later one in the list, or a question without a suggestion
- **THEN** the job fails, the run page says what is wrong, and nothing is handed on
