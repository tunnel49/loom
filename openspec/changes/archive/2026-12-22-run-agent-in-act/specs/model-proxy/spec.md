## MODIFIED Requirements

### Requirement: Claude Code in the agent's container reaches the model
While the step's agent runs, the act job SHALL run the model proxy with the subscription token,
and Claude Code in the agent's container SHALL reach the model through it with no setup of its own.
The job SHALL give the token to nothing but the proxy.

#### Scenario: The step's command asks the model
- **WHEN** Claude Code sends the agent's requests to the model
- **THEN** Anthropic receives them with the subscription token, the model's answers are in the job's log, and the token is neither in the agent's container nor in the log

#### Scenario: Anthropic refuses the token
- **WHEN** Anthropic answers that the token is invalid
- **THEN** the job fails, its log holds Anthropic's own message, and no patch is handed back

#### Scenario: The job has no token
- **WHEN** the act job is given no subscription token
- **THEN** the job fails before the agent's container starts, and its log names the missing secret
