## ADDED Requirements

### Requirement: The agent finds none of the job's tokens
Nothing that a program in the agent's container can read SHALL hold a token of the act job: Claude's, GitHub's, the
registry's or Google's. No process there SHALL have the variables with which a job asks for its identity,
`ACTIONS_ID_TOKEN_REQUEST_TOKEN` and `ACTIONS_ID_TOKEN_REQUEST_URL`, and no file SHALL hold their values. The
`CLAUDE_CODE_OAUTH_TOKEN` that Claude Code needs to start SHALL be a placeholder.

#### Scenario: A program looks for the job's tokens
- **WHEN** the act job has the four tokens and both variables in its environment, and its agent runs a program that searches the environment of every process, the agent's home folder and every other file, as far as it can read them
- **THEN** the program finds none of the tokens, neither variable and neither one's value, and the only `CLAUDE_CODE_OAUTH_TOKEN` it finds in an environment is the placeholder
