## Why

The dashboard is there to show what moves and what stands still. Its graph of the Themes covers the last day, since Grafana answers
such questions for at most 24 hours. So a Theme that rested today looks like one that nobody has touched for two weeks. It also shows only the
factory's work, though people complete issues without it. On 2026-12-26, a trial with GitHub's data showed the difference: seven of
the nine open Themes had moved within a day or so, "Security and least privilege" last did on 2026-12-23, and "Backstage catalogue" hadn't in 14 days.

Task: [loom#831](https://github.com/tunnel49/loom/issues/831), part of
[weave#52](https://github.com/tunnel49/weave/issues/52). The other ways are compared in
[weave#62](https://github.com/tunnel49/weave/issues/62).

## What Changes

- At its end, a flow sends with each open Theme when an issue in it was last completed, up to 14 days back.
- When GitHub can't say, the run page has a warning, and everything else is sent as today.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `runs-in-grafana`: adds "Grafana gets when each Theme last moved". The requirements it has stay as they are.

## Impact

- `build/` and `docs/factory-loop.md`. The standard library is enough, and no module is added.
- It is built on the change `builds-send-their-themes`: at its end, a flow sends a span without length, named `idle`, for every open Theme.
  That span gets the attribute `moved`, a number: the time in milliseconds since 1970, or 0. When GitHub doesn't give the times, the
  attribute is absent. The span for work in no Theme doesn't have it.
- Which issues a Theme holds is decided as in that change: the ones it lists, and all below them, across repositories.
- The closed issues are those of `loom`, `weave`, `tackler`, `temple` and `loom-e2e`, all public:
  `GET /repos/{owner}/{repo}/issues?state=closed&since={time}`. `since` is about the last update, so `closed_at` decides. The list has pull requests too,
  which don't count. `state_reason` is `completed` for the ones that do. An issue below another names it in `parent_issue_url`.
- In the trial this took 37 requests to GitHub. They use the token that the job has, are made once for each flow, at its end, and hold up no step.
- Temporal bills no Activity more. Without Grafana's settings, GitHub isn't asked.
- Decision record: [0039](../../../docs/decisions/0039-runs-are-sent-to-grafana-cloud/adr.md), which already has the flows send what should show.
- Not in it: the list on the dashboard, which is in `tunnel49/weave`.
