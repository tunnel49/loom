# 0004 — Agent workflows live in Loom and are called, not copied

Date: 2026-12-09 · Status: accepted

## Decision
shuttle, darner and needle are reusable workflows (`on: workflow_call`) in `tunnel49/loom`.
Product repos (created from `tunnel49/draft`) contain only thin caller workflows:

```yaml
jobs:
  shuttle:
    uses: tunnel49/loom/.github/workflows/shuttle.yml@main
    secrets: inherit
```

## Consequences
- Improving the factory updates every repo at once.
- A broken change on Loom `main` breaks every repo at once: test changes on a throwaway repo
  first, and consider pinning callers to a tag (`@v1`) once things stabilise.
