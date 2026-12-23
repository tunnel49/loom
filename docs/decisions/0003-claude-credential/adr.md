# Provisional: agents use the subscription's Claude token, kept in one place

**Decided:** agents sign in to Claude with `CLAUDE_CODE_OAUTH_TOKEN`, from the operator's Max plan. It is
one organization secret, and every workflow reads it from there.

**For your change**
- Don't store the token a second time. A workflow gets it passed from the one secret.
- Runs share the plan's limits with interactive use, so don't start more than is needed.
- A refused login (401) must show as an error, not fail quietly.
- An API key instead takes more than a new secret in the sandbox: the model proxy sends the credential as
  `Bearer`, and an API key goes in `x-api-key`.

**Turned down**
- A Console API key: paid by use, while the plan is already paid for.

**Look again when** the plan's limits stop the factory, or Anthropic changes its rules for automated use.
Moving the token to Google Secret Manager
([weave/ADR-0012](https://github.com/tunnel49/weave/tree/main/docs/decisions)) is
[#210](https://github.com/tunnel49/loom/issues/210).

**Evidence:** 2026-12-09. None beyond Anthropic's documentation: the two weren't compared.
