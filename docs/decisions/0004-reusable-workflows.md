# 0004 — Agent workflows live in Loom and are called, not copied

Date: 2026-12-09 · Status: accepted

## Decision
implement, fix, chat and merge (added in ADR 0005) are reusable workflows
(`on: workflow_call`) in `tunnel49/loom`. Product repos (created from `tunnel49/loom-template`) contain
only thin caller workflows, for example:

```yaml
permissions:        # a called workflow can only keep or reduce the caller's permissions
  contents: write
  issues: write
  pull-requests: write
  id-token: write   # claude-code-action swaps the OIDC token for a Claude App token
jobs:
  implement:
    uses: tunnel49/loom/.github/workflows/implement.yaml@main
    secrets: inherit
```

Each agent needs a slightly different trigger and permission list (fix and chat add
`actions: read`; merge needs `checks: read` and no secrets). The full set of callers is in
`docs/usage.md`, and each workflow's header carries its own.

## Consequences
- Improving the factory updates every repo at once.
- A broken change on Loom `main` breaks every repo at once: test changes on a throwaway repo
  first, and consider pinning callers to a tag (`@v1`) once things stabilise.
