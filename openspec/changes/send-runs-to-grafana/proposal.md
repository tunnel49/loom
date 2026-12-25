## Why

Whoever follows the factory can't see how a change moves. Its issue, its runs and its pull request are on different pages of
GitHub and Temporal, and GitHub's own pages show no numbers over time. Grafana Cloud's free tier can show both, and keeps them
for 14 days. But it can't fetch them: by its documentation, its GitHub data source gives neither a run's title nor a pull request's text, and
those are what tie a run to its pull request. So the flow, which knows both, has to send them.

It has to do so as things end. In a trial on 2026-12-25 with Grafana's trace store on our own data, the search listed 6 of 25
changes that were sent hours late, and all 25 of those sent right after they ended.

Task: [loom#713](https://github.com/tunnel49/loom/issues/713), part of
[weave#52](https://github.com/tunnel49/weave/issues/52).

## What Changes

- Each time a step of a flow has ended, the flow sends it to Grafana as a span. It sends the opening of a pull request too, and at its end
  itself.
- All spans for one issue are one trace, also when several flows worked on it.
- When Grafana can't be reached, the run page has a warning, and the flow ends as it would have.

## Capabilities

### New Capabilities

- `runs-in-grafana`: "Grafana gets each run as it ends" and "Grafana never changes how a flow ends".

### Modified Capabilities

None. The timeline that `change-build` describes gets bars more, "Send it to Grafana", and loses none.

## Impact

- `build/` and `docs/factory-loop.md`. The standard library is enough, and no module is added.
- The job gets three settings from its environment: `GRAFANA_OTLP_URL`, such as
  `https://otlp-gateway-prod-eu-central-0.grafana.net/otlp`, `GRAFANA_OTLP_USER`, a number, and `GRAFANA_KEY`. The lines in
  `build.yaml` that set them are added by hand afterwards. Until then, nothing is sent.
- A request is a `POST` to that address with `/v1/traces` behind it: OpenTelemetry's JSON (`resourceSpans`), with
  `Content-Type: application/json` and basic authentication with the user and the key. IDs are hexadecimal there, a trace's with 32 digits and a
  span's with 16, and times are strings of nanoseconds.
- Trace and span IDs are computed, never random: the trace's from the repository and issue, a step's from its GitHub run, a flow's from its run in
  Temporal. So a request that is sent twice adds nothing.
- A span's `service.name` is `flow`, `step` or `pull request`, which is what Grafana colours by.
- One request holds what is new since the last one, so that Temporal bills one Activity for a step and one for the end: five for a build with
  three reviewers.
- The key is neither printed nor in anything that Temporal keeps.
- A flow that is open when this is merged can't go on, since its history lacks the new Activities. So the pull request is merged while no
  flow is open.
- Decision record: [0039](../../../docs/decisions/0039-runs-are-sent-to-grafana-cloud/adr.md).
- Not in it: dashboards, what a build cost, merges, and Temporal's own numbers. A flow that is terminated or that times out in Temporal sends no
  end of itself.
