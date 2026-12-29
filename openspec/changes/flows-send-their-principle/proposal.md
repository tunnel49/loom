## Why

We want to get better at nine principles, and Grafana has a score for each of them. It can't show how much of the factory's time went to
each, or which of them got none, because the flows send only the times and Themes of their steps. The principle that a piece of work is for
stands in GitHub, in the field Pillar of its issue or of an issue above it. Grafana can't look it up there, since it only has what the
flows send.

Task: [loom#1021](https://github.com/tunnel49/loom/issues/1021), part of [loom#1018](https://github.com/tunnel49/loom/issues/1018).

## What Changes

- With each step, the flow sends one more span, which says which principle the step worked for, or that it was none.
- At its end, the flow sends a span without length for each of the nine principles, so that one without work is known too.
- When GitHub can't say what the principle is, the run page has a warning, and everything else is sent as today.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `runs-in-grafana`: adds "Grafana gets the principle of each step", "Grafana gets all nine principles" and "Without the principle, the rest is
  sent". The requirements it has stay as they are.

## What is sent

The new spans have the `service.name` `pillar`, which is what the field in GitHub and the scores in Grafana call a principle.

| | The span of a step | A span without length |
|---|---|---|
| Name | the step's | `idle` |
| Start and end | the step's | both the flow's end |
| Failure and its reason | the step's | none |
| `pillar`, a text | the principle; absent when there is none | the principle |
| `position`, a whole number | 1 to 9; absent unless `pillar` is one of the nine | 1 to 9 |
| `change` and `title` | as on every span | as on every span |
| `link` | the step's | absent |

- What the graph needs is on these spans themselves, because in our Grafana Cloud a search for traces comes back empty, while metrics queries over the
  same spans work. Such a query sorts its rows by the attributes it groups by, in the order they are named. Grouped by `position` and then `pillar`,
  the principles came in their order in a local Grafana, and the spans without length gave those without work a row.
- `pillar` has the names that `pillar_score` has in Grafana, so that a principle's time can stand beside its score. The field in GitHub calls the eighth
  `Humans spend their time on problems, not reviewing`. That value is sent as `Humans spend their time on problems, not on reviewing`.
- The spans of one flow are a trace of their own. Their IDs are computed, like the others, so that a request that is sent twice adds nothing.

## What GitHub is asked

`POST /graphql`, for one issue at a time, from the flow's issue upwards until one has the field, at most 20 levels up as for the Themes:

```graphql
query($owner: String!, $name: String!, $number: Int!) {
  repository(owner: $owner, name: $name) {
    issue(number: $number) {
      parent { number repository { nameWithOwner } }
      issueFieldValues(first: 100) {
        nodes { ... on IssueFieldSingleSelectValue { name field { ... on IssueFieldSingleSelect { name } } } }
      }
    }
  }
}
```

An answer for an issue that has the field, another field of another kind, and an issue above it:

```json
{"data": {"repository": {"issue": {
  "parent": {"number": 5, "repository": {"nameWithOwner": "tunnel49/weave"}},
  "issueFieldValues": {"nodes": [{"name": "Hand over goals, not tasks", "field": {"name": "Pillar"}}, {}]}
}}}}
```

- `parent` is `null` when there is no issue above. A field that is empty isn't among the nodes.
- GraphQL also refuses with the status 200, and then the answer has `errors`, each with a `message`. Such an answer counts as a refusal, also when it
  has `data` beside them. So does one without the issue.
- **The part about the field hasn't been tried.** It is written from what is known of GitHub's API, without a look at its documentation, and takes Pillar
  to be a field with a list of options. `parent` is in use in `internal/pillars`.

## Impact

- `build/` and `docs/factory-loop.md`. The standard library is enough, and no module is added. `build/` is a Go module of its own, so it can't use
  the list of the nine in `internal/pillars` and gets one of its own.
- The spans go in the requests that are sent anyway, and GitHub is asked where the title and the Themes are, so Temporal bills no Activity more. The
  token is the one that the job has.
- What GitHub gave holds for the rest of the job. After a refusal the next step asks again, as for the Themes. A step that was sent without its principle
  isn't sent again.
- Asking takes at most a quarter of the time that the Activity has left, as for the title and the Themes, so that Grafana gets the rest.
- The principle and the Themes don't depend on each other: when GitHub refuses one of them, the other is sent.
- **Before the approval, by hand:** the query above, once with `gh api graphql`, for an issue that has the field. If a name in it is wrong, it has to be
  corrected here.
- **After the merge, by hand:** a look at the first build of a Task whose Story has the field. It shows whether the job's token may read it. If not, a
  person has to change `build.yaml`.
- Decision record: [0039](../../../docs/decisions/0039-runs-are-sent-to-grafana-cloud/adr.md), which already has the flows send what should show.
- Not in it: the graph itself, which is made by hand in `tunnel49/weave`, and what a step cost
  ([loom#890](https://github.com/tunnel49/loom/issues/890)).
