## Why

The dashboard's graph "What the factory worked on" has a row for each Task. On 2026-12-25 that was 40 rows, which nobody can read as
a picture. A Theme is what we drive as a unit, so it is the row that says where the work goes. A graph of the work alone would still
leave out the Themes that nothing happens in, and those are what a person has to notice. In a trial with the factory's runs since
2026-12-23, 4 of the 9 open Themes had none.

Grafana can't look this up, because it only has what the flows send, and they send no Theme.

Task: [loom#825](https://github.com/tunnel49/loom/issues/825), part of
[weave#52](https://github.com/tunnel49/weave/issues/52).

## What Changes

- With each step, the flow sends a span for each open Theme that the step worked for, or one that names no Theme.
- At its end, the flow sends a span without length for every open Theme, and one that names no Theme, so that a Theme without work is known too.
- When GitHub can't say what the Themes are, the run page has a warning, and everything else is sent as today.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `runs-in-grafana`: adds "Grafana gets the Themes of each step" and "Without the Themes, the rest is sent". The requirements it has stay as they are.

## Impact

- `build/` and `docs/factory-loop.md`. The standard library is enough, and no module is added.
- The open Themes are the open issues of the type Theme in `tunnel49/loom` and `tunnel49/weave`: `GET /repos/{owner}/{repo}/issues?type=Theme&state=open`.
- A Theme's issues stand in its text under the heading `## Issues`, up to the next heading of that level. They may be under smaller headings there. Each
  is a list item that begins with its link, such as `- [loom#453](https://github.com/tunnel49/loom/issues/453): The factory can build every code change`.
  Only that first link counts. All nine open Themes have this form since 2026-12-26.
- An issue belongs to a Theme when the Theme lists it, or lists an issue above it. The issue above is `GET /repos/{owner}/{repo}/issues/{number}/parent`,
  which answers 404 when there is none. It can be in another repository, and it can have one above it in turn.
- An issue can be in several Themes, so its step then has several of these spans.
- The spans have `service.name` `theme` and the attributes `theme`, `change` and `link`, and `at`, a number: the step's start in milliseconds since 1970.
  A span of a step has the step's name, start, end and failure. One without length is named `idle` and is at the flow's end, with `at` 0 and no link.
- `theme` is the Theme's title without `Theme: ` in front. A span for work in no Theme doesn't have this attribute, nor has the
  one without length that stands for it. So a Theme may have any title, and the dashboard writes what stands on that row.
- These spans of one flow are a trace of their own, so that the trace of the change shows each step once. Their IDs are computed, like
  the others.
- They go in the requests that are sent anyway, and Temporal bills no Activity more. The calls to GitHub use the token that the job has.
- Without Grafana's settings, GitHub isn't asked for the Themes.
- Decision record: [0039](../../../docs/decisions/0039-runs-are-sent-to-grafana-cloud/adr.md), which already has the flows send what should show.
- Not in it: the graph itself, which is in `tunnel49/weave`, and work that the factory doesn't do
  ([loom#826](https://github.com/tunnel49/loom/issues/826)).
