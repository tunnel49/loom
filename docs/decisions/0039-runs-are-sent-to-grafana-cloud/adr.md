# Runs are sent to Grafana Cloud as they end

**Decided:** The factory's flows send what they did to Grafana Cloud's free tier as traces, right when it ends. One issue
is one trace. Grafana shows it, and GitHub stays the record.

**For your change**
- A flow or a step that is added is sent the same way: a span with its name, its times, how it ended and its link.
- Nothing may depend on Grafana: it can be down, and it forgets after 14 days.
- Send plain OpenTelemetry over HTTP, so that another store can take its place.
- Nothing private goes in a span, although Grafana isn't public.

**Turned down**
- Hosting Grafana ourselves: it costs too much for this.
- Grafana's GitHub data source: it gives neither a run's title nor a pull request's text, so nothing ties the two together.
- Sending everything once in a while: Grafana's search missed most of what came hours late.

**Look again when** 14 days are too short ([weave#51](https://github.com/tunnel49/weave/issues/51)), or the free tier's limits are
near.

**Evidence:** 2026-12-25. Tried on a local Grafana with our own data; Grafana Cloud itself wasn't tried
([weave#52](https://github.com/tunnel49/weave/issues/52)).
