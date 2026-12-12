# tdd

One skill per step of test-driven development, for Loom's workers. TDD is a process, and the
workflow runs it: it picks the step, gives the worker its scope, and checks the result (the test
fails before green, nothing outside the worker's files changed, the history replays). Each skill
only tells the worker how to do its one step in the repo it is in.

| Skill | Step | Leaves behind |
|---|---|---|
| `behaviour-tests` | Tests from a change's spec scenarios, before any code | Failing tests, one or more per scenario |
| `test-list` | Plan the inner loop for one task | The list, next item marked |
| `failing-test` | Red: one new test | One failing test |
| `make-it-pass` | Green: least code to pass it | Suite green |
| `refactor` | Improve the design, same behaviour | Suite green |

Each step ends in its own commit (`red:`, `green:`, `refactor:` …) unless the workflow names
the subject, so a check can replay the cycle from the history.

## Install

The plugin is in Loom's marketplace (`.claude-plugin/marketplace.json` at the repo root).
In a workflow, use the same loom ref as the workflow that calls it:

```yaml
- uses: anthropics/claude-code-action@v1
  with:
    plugin_marketplaces: https://github.com/tunnel49/loom.git
    plugins: tdd@loom
```

In a Claude Code session: `/plugin marketplace add tunnel49/loom`, then `/plugin install tdd@loom`.
