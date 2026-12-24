## ADDED Requirements

### Requirement: The run page says how the agent's run went
When the agent has stopped, the act job SHALL say on the run page how many turns it took, for how long it
ran, how many tokens it used and what they cost at list price, as Claude Code gives them. Tokens read from the
cache SHALL be told apart from the other input. When Claude Code fails, the job's error on the run page SHALL
hold its reason beside its exit status. No line of what comes from Claude Code SHALL act as a workflow command.

#### Scenario: An agent that finished
- **WHEN** Claude Code ends with success and gives 15 turns, 245 seconds, 21,813 input tokens and 206,039 read from the cache, 12,981 output tokens and $0.24
- **THEN** the run page has one notice, which holds all of these figures and nothing of the agent's report

#### Scenario: An agent that failed
- **WHEN** Claude Code reaches its limit of turns, or Anthropic refuses its request, and it exits with status 1
- **THEN** the job fails, its error on the run page holds the exit status and Claude Code's own reason, and the run page has the figures too

#### Scenario: A reason of several lines
- **WHEN** Claude Code's reason has several lines, one of which is a workflow command
- **THEN** the run page shows all of them in the one error, and the command doesn't act

#### Scenario: No figures
- **WHEN** Claude Code stops without giving its figures
- **THEN** the job succeeds or fails as it would have with them, and its log says that there are none
