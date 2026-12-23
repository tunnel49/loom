# Loom's settings for this organization

This branch holds only settings, no code, and shares no history with `main`. Loom's workflows read
`settings.env` from it. It has `main`'s protection: every change goes through an approved pull request.
It is public, so it holds no secrets.

A change here starts no run. The next one uses it. Why:
[weave 0011](https://github.com/tunnel49/weave/blob/main/docs/decisions/0011-settings-on-environment-branch.md).

| Setting | What it is |
|---|---|
| `WIF_PROVIDER`, `GOOGLE_PROJECT` | how the sandbox's jobs sign in to Google Cloud, and the project they work in |
| `ARTIFACT_KEY` | the Cloud KMS key that the sandbox's artifacts are encrypted with |
| `APP_SETUP_CLIENT_ID` | client ID of the App `tunnel49-loom-app-setup` |
| `FINALIZE_CLIENT_ID` | client ID of the App `tunnel49-loom-finalize` |
