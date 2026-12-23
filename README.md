# Loom's settings for this organization

This branch holds only settings, no code, and shares no history with `main`. Loom's workflows read
`settings.env` from it. It has `main`'s protection: every change goes through an approved pull request.
It is public, so it holds no secrets.

A change here starts no run. The next one uses it. Why:
[weave 0011](https://github.com/tunnel49/weave/blob/main/docs/decisions/0011-settings-on-environment-branch.md).
