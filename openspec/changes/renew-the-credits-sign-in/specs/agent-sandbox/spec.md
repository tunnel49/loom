## ADDED Requirements

### Requirement: The run page says what paid for a Step that started on the credits
When the agent of a Step that the act job was told the API credits pay for has stopped, also when it failed, a notice on the run page SHALL
say that the credits paid from start to end, or that the subscription took over, at what time (UTC) and why, in the words of the service
that refused the last try. The job's log SHALL hold no token and nothing that the job asks GitHub for one with.

#### Scenario: The credits paid to the end
- **WHEN** a Step starts on the credits, the job signs in again once, and the agent is done
- **THEN** the run page has one notice on what paid, which says that the credits paid from start to end

#### Scenario: The subscription took over
- **WHEN** Claude's API refuses each try to sign in again with the status 401 and the message `Authentication failed`, and the subscription takes over at 10:09:30 UTC
- **THEN** the run page has one notice on what paid, which says that the subscription took over at 10:09:30 UTC and that the Step uses its weekly limit from then on, and holds `401` and `Authentication failed`

#### Scenario: The agent fails after the subscription took over
- **WHEN** the subscription has taken over, and Claude Code exits with status 1 later
- **THEN** the job fails, and the run page has the notice that the subscription took over

#### Scenario: GitHub can't be reached
- **WHEN** no connection to the address in `ACTIONS_ID_TOKEN_REQUEST_URL` can be made when the job signs in again
- **THEN** the notice says that the connection for GitHub's token failed, and the job's log holds neither that address nor the value of `ACTIONS_ID_TOKEN_REQUEST_TOKEN`

## MODIFIED Requirements

### Requirement: The agent finds none of the job's tokens
Nothing that a program in the agent's container can read SHALL hold a token of the act job: Claude's, GitHub's, the
registry's or Google's, also one that the job gets while the agent works. No process there SHALL have the variables with which a job asks
for its identity, `ACTIONS_ID_TOKEN_REQUEST_TOKEN` and `ACTIONS_ID_TOKEN_REQUEST_URL`, and no file SHALL hold their values. The
`CLAUDE_CODE_OAUTH_TOKEN` that Claude Code needs to start SHALL be a placeholder.

#### Scenario: A program looks for the job's tokens
- **WHEN** the act job has the four tokens and both variables in its environment, and its agent runs a program that searches the environment of every process, the agent's home folder and every other file, as far as it can read them
- **THEN** the program finds none of the tokens, neither variable and neither one's value, and the only `CLAUDE_CODE_OAUTH_TOKEN` it finds in an environment is the placeholder

#### Scenario: A program looks after a new sign-in
- **WHEN** a Step started on the credits, the job has signed in again, and then the agent runs that program
- **THEN** the program finds neither the credits' first token nor the new one, nor the token from GitHub that was exchanged for it, nor the subscription's, and none of them is in the job's log
