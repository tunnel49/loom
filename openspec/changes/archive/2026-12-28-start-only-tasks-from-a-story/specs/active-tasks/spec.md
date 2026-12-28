## ADDED Requirements

### Requirement: Only a Task that came out of a Story is started
For a Task in loom, the flows `task`, `propose` and `build` SHALL start a step only when the flow `split` filed the Task, when somebody on the
list in loom's settings did, or when it was filed before the time set there. Otherwise, and when the setting can't be read, they SHALL start
no step, and SHALL fail and say why. They SHALL not look at who filed a Task in another repository.

#### Scenario: A Task that the factory made from a Story
- **WHEN** one of the three flows is started for a Task in loom that the flow `split` filed, and the list is empty
- **THEN** the flow goes on as it would have without this rule

#### Scenario: A Task that a session filed
- **WHEN** one of the three flows is started for a Task in loom that `a-user` filed after the time in the setting, and the list is empty
- **THEN** no step is started, and the flow fails, names `a-user` and says that the work needs a Story

#### Scenario: A Task from before
- **WHEN** the flow `task` is started for an active Task in loom that `a-user` filed before the time in the setting
- **THEN** the flow goes on as it would have without this rule

#### Scenario: Somebody on the list
- **WHEN** the flow `task` is started for an active Task in loom that `a-user` filed after the time in the setting, and `a-user` is on the list
- **THEN** the flow goes on as it would have without this rule

#### Scenario: A Task in another repository
- **WHEN** the flow `task` is started for an active Task in loom-e2e that `a-user` filed after the time in the setting
- **THEN** the flow goes on as it would have without this rule

#### Scenario: The setting can't be read
- **WHEN** the setting lacks the time, and one of the three flows is started for a Task in loom
- **THEN** no step is started, and the flow fails and names the file
