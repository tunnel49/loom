## ADDED Requirements

### Requirement: The credits' sign-in is renewed while the agent works
When the act job is told that the API credits pay for its token and when that ends, it SHALL sign in to Claude again two minutes before the
end of each token, with a new token from GitHub for each try, for as long as the agent works. The proxy SHALL send the newest token with
each new request. No request SHALL be refused or broken off because of a change of token. The sign-in that starts a Step on the credits
SHALL hand on when its token ends.

#### Scenario: A review that outlasts several tokens
- **WHEN** a review starts on the credits, its agent works until the third new token is in use, and Claude's API refuses each token once it has ended and each token from GitHub that it was given before
- **THEN** no request of the agent's is refused, each carries a token of the credits, and the review hands back its findings

#### Scenario: An answer that is still being streamed
- **WHEN** the proxy gets a new token while Anthropic streams the answer to a request that came with the old one
- **THEN** the agent gets all of that answer, and its next request reaches Anthropic with the new token

#### Scenario: A Step that isn't a review
- **WHEN** a Step that hands back a patch starts on the credits and its agent works for longer than the first token lasts
- **THEN** no request of the agent's is refused, and the Step hands back its patch

#### Scenario: The first sign-in says when its token ends
- **WHEN** the credits can pay, and Claude's API answers the sign-in before the agent starts with a token and an `expires_in` of 600
- **THEN** the job's later steps can read the token and the time at which it ends, ten minutes after the answer

#### Scenario: A job that isn't told that the credits pay
- **WHEN** the act job gets a token in `CLAUDE_CODE_OAUTH_TOKEN` and isn't told that the credits pay for it, whatever else is in its environment
- **THEN** every request of the agent's carries that token, the job asks neither GitHub nor Claude for another, and the run page has no notice on what paid

### Requirement: The subscription takes over when the sign-in can't be renewed
When a try to sign in again fails, the act job SHALL try again 15 seconds later. When there is no new token 30 seconds before the old one
ends, the proxy SHALL send the subscription's token with each request from then on, until the agent is done, and the job SHALL NOT sign in
again.

#### Scenario: One try fails
- **WHEN** Claude's API answers the first try to sign in again with the status 500, and the second with a token
- **THEN** the second try came with another token from GitHub than the first, and the agent's requests carry the credits' tokens alone

#### Scenario: Every try fails
- **WHEN** a review starts on the credits, Claude's API refuses each try to sign in again, and the agent works on after the first token has ended
- **THEN** no request of the agent's is refused, those after the change carry the subscription's token, and the review hands back its findings

#### Scenario: GitHub doesn't answer
- **WHEN** GitHub takes the request for a new token and never answers it
- **THEN** the proxy has the subscription's token 30 seconds before the old one ends all the same

## MODIFIED Requirements

### Requirement: Claude Code in the agent's container reaches the model
While the step's agent runs, the act job SHALL run the model proxy with the token of what pays for the step, the subscription or the API
credits, and Claude Code in the agent's container SHALL reach the model through it with no setup of its own.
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
