## ADDED Requirements

### Requirement: A run says which models answered
When the agent has stopped, the act job SHALL name on the run page each model that Claude Code says it used. When Claude Code
went on with another model after a refusal, the run page SHALL have a warning that names both, and the report that the job
hands on SHALL start with the sentence `After a refusal, <the other model> went on with the work of <the first model>.` The
agent's own words SHALL follow unchanged.

#### Scenario: One model
- **WHEN** Claude Code ends with success and gives `claude-sonnet-5-5` as the only model it used
- **THEN** the run page names `claude-sonnet-5-5`, has no warning, and the report is the agent's own words alone

#### Scenario: Another model went on
- **WHEN** `claude-sonnet-5-5` refuses, `claude-sonnet-5` goes on, and the agent changes a file and ends with a report
- **THEN** the job succeeds, the run page has a warning that names both models, and the report is `After a refusal, claude-sonnet-5 went on with the work of claude-sonnet-5-5.` and after it the agent's own words

#### Scenario: Another model went on, and there is no report
- **WHEN** another model goes on after a refusal, and the agent changes a file and leaves no report
- **THEN** the job hands on a report that is that sentence alone

#### Scenario: Two models without a refusal
- **WHEN** Claude Code gives two models that it used, and no refusal
- **THEN** the run page names both, and has no warning

#### Scenario: The other model fails too
- **WHEN** another model goes on after a refusal, and Claude Code then fails
- **THEN** the job fails as it does today, and the run page has the warning too
