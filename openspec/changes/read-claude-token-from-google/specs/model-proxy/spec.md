## ADDED Requirements

### Requirement: The act job reads the subscription token from Google
When the setting `CLAUDE_TOKEN_SECRET` names a secret in Google Secret Manager, the act job SHALL take the subscription
token from the latest version of that secret, with its own sign-in to Google Cloud, and from nowhere else. When it doesn't
get the token there, it SHALL fail before the agent starts. Without the setting it SHALL use the organization secret
`CLAUDE_CODE_OAUTH_TOKEN` when it is given that.

#### Scenario: The token is in Google
- **WHEN** the act job runs with the setting, and is given another token as the organization secret
- **THEN** it asks Google for the latest version of the secret that the setting names, and the model proxy gets the token from Google and not the other one

#### Scenario: The token was pasted with a line break
- **WHEN** the value in Google ends in a line break
- **THEN** the model proxy gets the token without it

#### Scenario: Google refuses to give the token
- **WHEN** Google answers the act job's request for the token with a refusal, and the job is given a token as the organization secret too
- **THEN** the job fails with an error that holds Google's own status and message, no agent was started, and nothing is uploaded

#### Scenario: Google gives no token
- **WHEN** Google can't be reached, or its answer holds no token
- **THEN** the job fails with an error that says which of the two it was and shows nothing of the answer, no agent was started, and nothing is uploaded

#### Scenario: The setting isn't there yet
- **WHEN** the act job runs without the setting, and is given the organization secret
- **THEN** the model proxy gets the organization secret's token, and the job doesn't ask Google for one

### Requirement: A token from Google is hidden in the log
The act job SHALL have GitHub hide the subscription token that it read from Google in the job's log, before it gives the
token to anything else. Beside the line that does so, it SHALL print neither that token nor the one of its sign-in to
Google Cloud.

#### Scenario: The log after the token was read
- **WHEN** the act job has read the token from Google and the agent has run
- **THEN** the job told GitHub to hide the token before the model proxy started, that line acted as a workflow command, and neither token is anywhere else in the log

## MODIFIED Requirements

### Requirement: Claude Code in the agent's container reaches the model
While the step's agent runs, the act job SHALL run the model proxy with the subscription token,
and Claude Code in the agent's container SHALL reach the model through it with no setup of its own.
The job SHALL give the token to nothing but the proxy, and to GitHub only to have it hidden in the log.

#### Scenario: The step's command asks the model
- **WHEN** Claude Code sends the agent's requests to the model
- **THEN** Anthropic receives them with the subscription token, the model's answers are in the job's log, and the token is neither in the agent's container nor shown in the log

#### Scenario: Anthropic refuses the token
- **WHEN** Anthropic answers that the token is invalid
- **THEN** the job fails, its log holds Anthropic's own message, and no patch is handed back

#### Scenario: The job has no token
- **WHEN** the act job is given neither the setting `CLAUDE_TOKEN_SECRET` nor the organization secret
- **THEN** the job fails before the agent's container starts, and its log names the missing setting
