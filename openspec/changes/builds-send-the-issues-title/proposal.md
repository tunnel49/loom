## Why

The dashboard's list of what the factory worked on names each change by its number, such as `loom#713`. Nobody knows the numbers by
heart, so the list doesn't say what the work was. The page for one change has the same fault. Both were seen in use on 2026-12-26.

Grafana can't look the title up, because it only has what the flows send, and they send no title.

Task: [loom#829](https://github.com/tunnel49/loom/issues/829), part of
[weave#52](https://github.com/tunnel49/weave/issues/52).

## What Changes

- Everything a flow sends to Grafana has the title of its issue, beside the number.
- When GitHub doesn't give the title, the run page has a warning, and everything else is sent as today.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `runs-in-grafana`: adds "Grafana gets the title of the issue". The requirements it has stay as they are.

## Impact

- `build/` and `docs/factory-loop.md`. The standard library is enough, and no module is added.
- The spans get one more attribute, `title`, as GitHub has it: `GET /repos/{owner}/{repo}/issues/{number}`. Without a title, the attribute is absent.
- The spans for the Themes, from the change `builds-send-their-themes`, have it too. That change is built first.
- A flow asks for the title once, with the token that the job has. A title that changes later shows from the next flow on.
- Temporal bills no Activity more: GitHub is asked where the Themes are.
- Titles are public already, since the issues are.
- Decision record: [0039](../../../docs/decisions/0039-runs-are-sent-to-grafana-cloud/adr.md), which already has the flows send what should show.
- Not in it: how the dashboard shows the title, which is in `tunnel49/weave`.
