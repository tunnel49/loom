# Loom's settings for this organization

This branch holds only settings, no code, and shares no history with `main`. Loom's workflows read
`settings.env` from it. It has `main`'s protection: every change goes through an approved pull request.
It is public, so it holds no secrets.

A change here starts no run. The next one uses it. Why:
[weave 0011](https://github.com/tunnel49/weave/blob/main/docs/decisions/README.md).

| Setting | What it is |
|---|---|
| `WIF_PROVIDER`, `GOOGLE_PROJECT` | how the sandbox's jobs sign in to Google Cloud, and the project they work in |
| `ARTIFACT_KEY` | the Cloud KMS key that the sandbox's artifacts are encrypted with |
| `APP_SETUP_CLIENT_ID` | client ID of the App `tunnel49-loom-app-setup` |
| `FINALIZE_CLIENT_ID` | client ID of the App `tunnel49-loom-finalize` |
| `MERGE_CLIENT_ID` | client ID of the App `tunnel49-loom-merge` |
| `SESSIONS_CLIENT_ID` | client ID of the App `tunnel49-loom-sessions` |
| `INTAKE_CLIENT_ID` | client ID of the App `tunnel49-loom-intake` |
| `AUDIT_DISPATCH_CLIENT_ID` | client ID of the App `tunnel49-loom-audit-dispatch` |
| `AUDIT_CLIENT_ID` | client ID of the App `tunnel49-temple-audit` |
| `RENOVATE_CLIENT_ID` | client ID of the App `tunnel49-weave-renovate` |
| `TEMPORAL_NAMESPACE` | the namespace in Temporal Cloud that builds run in |
| `TEMPORAL_API_KEY_SECRET` | the secret in Google Secret Manager that holds the key to it; the key itself is never here |
| `TEMPORAL_PRICE` | what a million Actions cost in dollars, support included: Temporal's list price, for the cost shown after a build |
| `TEMPORAL_CREDIT`, `TEMPORAL_CREDIT_ENDS` | the free credit in dollars, and its last day |
| `GRAFANA_OTLP_URL`, `GRAFANA_OTLP_USER` | where builds send what they did in Grafana Cloud, and the number of our stack there |
| `GRAFANA_KEY_SECRET` | the secret in Google Secret Manager that holds the key for it; the key itself is never here |
| `CLAUDE_FEDERATION_RULE`, `CLAUDE_ORGANIZATION`, `CLAUDE_WORKSPACE` | how the reviewers sign in to Claude's API, for the plan's monthly API credits: the rule that trusts loom's jobs, and the organization and workspace it belongs to. Without the rule, the subscription pays |
