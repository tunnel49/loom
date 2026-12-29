# Loom

A personal AI factory on GitHub: label an issue `loom:queued`, get a tested pull request back.

- **implement** implements issues, **fix** fixes red CI, **chat** answers `@claude`,
  **merge** merges what the operator approved.
- **ci** is each repo's CI gate; **repo-setup** prepares a repo; **loom-template** is the template.

Docs:
- [docs/design.md](docs/design.md): how it works, with diagrams
- [docs/factory-loop.md](docs/factory-loop.md): the loop being built on Temporal, issue to merged PR
- [docs/core-and-scaffold.md](docs/core-and-scaffold.md): how the code meets the outside, and how tests take its place
- [docs/usage.md](docs/usage.md): setting up a repo, daily use, unsticking a ticket
- [docs/agents.md](docs/agents.md): each agent's trigger, permissions, guardrails and limits
- [docs/setup.md](docs/setup.md): org and repo settings, the Apps, rulesets, a new product repo
- [docs/conventions.md](docs/conventions.md): PR titles, descriptions and squash merges
- [FACTORY.md](FACTORY.md): what the factory's own agents need to know about the code here
- [CLAUDE.md](CLAUDE.md), [docs/decisions](docs/decisions)

## License

[MIT](LICENSE), copyright tunnel49. The same license applies to every Loom repo.
