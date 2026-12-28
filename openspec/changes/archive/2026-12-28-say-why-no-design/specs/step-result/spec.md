## ADDED Requirements

### Requirement: A proposal that changes nothing hands on the reason
When the patch of the step `propose` changes nothing and its agent left a report, the finalize job SHALL hand that report on
word for word, for the flow that ran the step, as the run's artifact `no-change`. The job SHALL still fail, and say that the
patch changes nothing. When the job fails for another reason, or the step is another one, it SHALL hand on no such artifact.

#### Scenario: The agent's reason is handed on
- **WHEN** the step `propose` hands back an empty patch and the report "The Task takes two changes."
- **THEN** the finalize job fails and says that the patch changes nothing, and the artifact `no-change` holds that report word for word and nothing else

#### Scenario: No reason to hand on
- **WHEN** the step `propose` hands back an empty patch without a report, or a patch that is rejected with a report
- **THEN** the finalize job fails, and there is no artifact `no-change`

#### Scenario: Another step changes nothing
- **WHEN** the step `implement` hands back an empty patch and a report
- **THEN** the finalize job fails and says that the patch changes nothing, and there is no artifact `no-change`
