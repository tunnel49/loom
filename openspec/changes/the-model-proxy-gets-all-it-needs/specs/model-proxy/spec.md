## MODIFIED Requirements

### Requirement: The credential is added outside the sandbox
The model proxy SHALL add the model credential to each request it forwards. The credential
SHALL never be readable inside the agent's container, and a credential the agent sends SHALL never
reach Anthropic. The proxy SHALL send the credential only to a server that proves it is
Anthropic's, with a certificate for `api.anthropic.com` that one of the authorities the proxy was
given has signed. It SHALL trust no other authority.

#### Scenario: A request through the proxy
- **WHEN** the agent, in its container with no network, sends a model request with no credential
- **THEN** Anthropic receives it with the subscription token, and the agent gets Anthropic's answer

#### Scenario: The agent sends its own credential
- **WHEN** the agent sends a request with its own `Authorization` or `x-api-key` header, or a cookie
- **THEN** Anthropic receives only the proxy's credential

#### Scenario: A server that isn't Anthropic's
- **WHEN** the server that answers for Anthropic has a certificate for another name, or one for `api.anthropic.com` that none of the authorities the proxy was given has signed
- **THEN** it receives no request and no credential, and the agent gets an error

### Requirement: A proxy that can't start fails the step
The proxy SHALL start only when it is given the model credential, the address of the model and the
certificates of the authorities to trust. When one or more of them are missing, its message SHALL
name each. When the proxy can't start, the step SHALL fail before the agent starts, with the
proxy's own message in its log.

#### Scenario: The proxy can't start
- **WHEN** the proxy stops before it accepts requests
- **THEN** starting it fails, and the log holds the reason it gave

#### Scenario: No credential
- **WHEN** the proxy is given no model credential
- **THEN** starting it fails, with a message that names the missing secret

#### Scenario: No address of the model
- **WHEN** the act job has everything it needs but `ANTHROPIC_ADDRESS`, which is unset or empty
- **THEN** the job fails before any container starts, and its error names `ANTHROPIC_ADDRESS` and not `ANTHROPIC_CA`

#### Scenario: No certificates to trust
- **WHEN** the act job has everything it needs but `ANTHROPIC_CA`, which is unset or empty
- **THEN** the job fails before any container starts, and its error names `ANTHROPIC_CA` and not `ANTHROPIC_ADDRESS`

#### Scenario: Several are missing
- **WHEN** the act job is given no `CLAUDE_CODE_OAUTH_TOKEN`, no `ANTHROPIC_ADDRESS` and no `ANTHROPIC_CA`
- **THEN** the job fails before any container starts, and its error names all three
