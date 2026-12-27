## MODIFIED Requirements

### Requirement: Tasks are checked, shown and handed on
When a step's result is Tasks, the finalize job SHALL check their form, show on the run page what the Story means, the Tasks and what is
unclear, or why the Story is turned down, and hand all of it on as the run's artifact `tasks`. It SHALL fail and hand on nothing when the
form is wrong. It SHALL get no token that can write to a repository, and SHALL file nothing itself.

#### Scenario: Tasks and a question
- **WHEN** the step `split` hands back what the Story means, two Tasks, the second after the first, and a question with a suggestion
- **THEN** the job passes, the run page shows what the Story means, the two titles with their changes and the question, the artifact `tasks` holds all of it word for word, and the job doesn't sign in as the App

#### Scenario: Two empty lists
- **WHEN** the step hands back what the Story means, no Task and nothing unclear
- **THEN** the job passes, the run page says that there is nothing to file, and the artifact holds what the Story means and two empty lists

#### Scenario: The Story is turned down
- **WHEN** the step hands back a reason for turning the Story down and two empty lists, with or without what the Story means
- **THEN** the job passes, the run page says that the Story is turned down and why, and the artifact holds the reason word for word

#### Scenario: Tasks in the wrong form
- **WHEN** the step hands back a Task that lacks a part, one whose change has a name that OpenSpec wouldn't take, two with the same change, one that comes after a later one in the list, a question without a suggestion, neither what the Story means nor a reason for turning it down, or such a reason together with a Task or a question
- **THEN** the job fails, the run page says what is wrong, and nothing is handed on
