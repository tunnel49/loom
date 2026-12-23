## Why

Temporal bills every start and every retry, and a credit covers it all until 2027-03-23. A fault that
repeats itself would go unseen until the credit is gone. Temporal documents no alert and no spending
limit, and its billing API needs a key that can also change billing.

Task: [loom#411](https://github.com/tunnel49/loom/issues/411), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- Adds a command, `build/cmd/use`, that adds up what Temporal billed for the builds in the namespace,
  shows it with its cost at list price, and opens an issue when a limit is passed.

## Capabilities

### New Capabilities

- `temporal-use`: what Temporal is used for and costs. Adds "Use and cost are shown" and "An issue
  warns before use costs money".

### Modified Capabilities

None.

## Impact

- ci downloads Temporal's CLI, whose local server the tests run against.
- Not here: the job that runs the command after each build. It comes with the form that starts a
  build ([loom#409](https://github.com/tunnel49/loom/issues/409)).
