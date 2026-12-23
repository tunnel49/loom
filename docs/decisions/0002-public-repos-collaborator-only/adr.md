# Loom's repos are public, and only collaborators contribute

**Decided:** factory repos are public. Only collaborators open issues and pull requests.

**For your change**
- Everything in a repo is public, Actions logs included: no secrets, private data or `.env` files.
- An outsider's text never reaches an agent. Strangers can still comment, so agents don't read comments
  unless the author was checked ([0007](../0007-operators-role/adr.md)).
- No `pull_request_target`, and no agent runs on a fork's pull request.
- Work that has to be private goes in a private repo, with limited Actions minutes.

**Turned down**
- Private repos: Actions minutes are limited there, and free in public ones.
- Public repos open to everyone: a stranger's text could steer an agent that holds secrets.

**Look again when** [#138](https://github.com/tunnel49/loom/issues/138) is taken up. It asks to separate a
repo's visibility from who may contribute.

**Evidence:** 2026-12-09, from GitHub's documentation. The settings are in [setup.md](../../setup.md).
