## Why

The command `pillars` works out the scores of the project's pillars for a week and prints them where it is run. They can't be seen on a
phone, and nothing keeps the scores of the days before, so nobody sees whether we are getting better. Grafana can show both, once it gets
the scores each time they are worked out.

The way a metric is counted will change now and then, and its score then jumps although the week was no better or worse. So what is
sent has to say how each metric was counted.

Task: [loom#894](https://github.com/tunnel49/loom/issues/894), part of [weave#85](https://github.com/tunnel49/weave/issues/85). It is built after the
change `the-pillars-are-the-nine-principles`, whose pillars its scenarios name.

## What Changes

- `go run ./cmd/pillars --send` scores the week that ends now, prints it as today, and then sends it to Grafana. Without `--send` the command
  does what it does today and sends nothing, also when Grafana's settings are there.
- `--send` together with an end of the week, whichever it is, is refused before GitHub is asked, with the exit code 2, as wrong arguments are
  today. Grafana takes no old numbers after newer ones. The same goes for `--send` when a setting is missing, and the error names it.
- When Grafana refuses or can't be reached, the scores are on standard output all the same, the reason is on standard error, and the exit
  code is 1.

## What is sent

One request holds everything. Each number is a gauge's data point, with the end of the week as its time: the moment that the command took
as now, the same for all.

| Gauge | Its value | Its attributes |
|---|---|---|
| `pillar_metric_good_cases` | the metric's good cases | `pillar`, `metric`, `counting` |
| `pillar_metric_all_cases` | all its cases | `pillar`, `metric`, `counting` |
| `pillar_metric_score` | its score, 1 to 5 | `pillar`, `metric`, `counting` |
| `pillar_score` | the pillar's score as printed, with one decimal | `pillar` |

- `pillar` and `metric` are the names as printed, such as `Humans spend their time on problems, not on reviewing`
  and `Nobody had to approve it`.
- `counting` is the mark of the way the metric is counted: a whole number, sent as text. It stands beside the metric in the code, and is
  `1` for each of the five now. It goes up by one whenever a change makes the same week give other numbers for that metric. Changing it
  there is the only edit needed, so no test repeats the marks that the five metrics have.
- A metric that isn't measured has no data point in `pillar_metric_score`, and a pillar without a score none in `pillar_score`. A gauge without
  any data point is left out. The two counts are always sent, also when they are 0.

The request is OpenTelemetry's JSON over HTTP, `POST <GRAFANA_OTLP_URL>/v1/metrics`, with `Content-Type: application/json` and HTTP Basic
authentication with the user and the key. A slash at the end of the setting makes no difference. Shortened to one gauge with one data point:

```json
{"resourceMetrics": [{
  "resource": {"attributes": [{"key": "service.name", "value": {"stringValue": "pillars"}}]},
  "scopeMetrics": [{
    "scope": {"name": "loom"},
    "metrics": [{"name": "pillar_metric_good_cases", "gauge": {"dataPoints": [{
      "timeUnixNano": "1798365600000000000",
      "asDouble": 329,
      "attributes": [
        {"key": "pillar", "value": {"stringValue": "Define and enforce the qualities you care about"}},
        {"key": "metric", "value": {"stringValue": "Work leads back to a Story"}},
        {"key": "counting", "value": {"stringValue": "1"}}
      ]
    }]}}]
  }]
}]}
```

Every value is an `asDouble`. A gauge gets no `unit`, since Grafana would add to its name.

## What Grafana answers

From OpenTelemetry's and Grafana's documentation. **It hasn't been tried with our key.**

- All was taken: status 200, with an empty body, or JSON in which `partialSuccess` is missing or empty.
- Some numbers weren't taken: status 200 with `{"partialSuccess": {"rejectedDataPoints": "2", "errorMessage": "…"}}`. A number above 0 there is a
  refusal, and `errorMessage` is Grafana's message.
- Any other status is a refusal, such as one in the 400s for a key without the right to write metrics. The reason is in the body. The error has
  the status and the body's text, whatever its form.
- A body with the status 200 that is neither empty nor JSON is a refusal too, since nobody can tell from it what was taken.
- No answer within a minute counts as not reached.

The request is sent once. Whoever ran the command sees that it failed, and can run it again.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `pillar-scores`: adds "Grafana gets the scores when asked", "What is sent says how a metric was counted", "A refusal by Grafana is shown"
  and "What can't be sent is refused at once". No requirement of today changes.

## New sentences

The scenarios run as tests, and no sentence of the glossary speaks of Grafana. These 15 are new, for the section "Sentences about the pillars".
In that section, Grafana's three settings are there unless a sentence says otherwise, also when the command isn't asked to send. The key is
`a-grafana-key`.

Before the run:

- `the metric {} is now counted in the way {}`: the mark beside that metric is this one, and the other metrics keep theirs.
- `Grafana answers with the status {} and the body {}`: it answers every request so. Without this sentence it takes everything, with the
  status 200 and the body `{}`.
- `Grafana can't be reached`: nothing answers at its address.
- `the setting {} is missing`: the environment has no setting of that name, and has the others.

The run:

- `the pillars are scored and sent at {}`: the command runs with `--send` and no end, and that time is now.
- `the pillars are scored and sent for the week that ends at {}`: the command runs with `--send` and with that time as its `end`.

After the run:

- `Grafana gets {} good cases of {} and the score {} for the metric {}`: in the one request that Grafana got, these are the metric's three numbers,
  each once, with the metric's pillar and the time of the run.
- `Grafana gets {} good cases of {} and no score for the metric {}`: the same for its two counts, and there is no score for it.
- `Grafana gets the score {} for the pillar {}`: in that request, this is the pillar's score, once, with the time of the run.
- `Grafana gets no score for the pillar {}`: in that request, there is none for it.
- `Grafana gets the way of counting {} for the metric {}`: in that request, each number of the metric has that mark.
- `Grafana gets nothing`: no request reached Grafana.
- `the sending fails and says {}`: the exit code is 1, standard output has the scores exactly as a run that doesn't send prints them, and those words
  are in the error.
- `the scoring is refused and says {}`: the exit code is 2, standard output is empty, and those words are in the error.
- `nothing that is printed holds {}`: those words are neither in standard output nor in the error.

## Impact

- `cmd/pillars`, `internal/pillars` and the section "Score the pillars" in `docs/usage.md`. The standard library is enough, and no module is added.
- The settings `GRAFANA_OTLP_URL` (such as `https://otlp-gateway-prod-eu-west-2.grafana.net/otlp`), `GRAFANA_OTLP_USER` (a number) and
  `GRAFANA_KEY` exist already, for the factory's runs. `build/` sends those as traces. It is a Go module of its own, so its code can't be
  used here, and it doesn't change.
- Scores go as metrics and not as traces, since questions about traces cover at most 24 hours in Grafana and scores need weeks. The rest of decision
  record 0039 holds: plain OpenTelemetry over HTTP, so that another store can take Grafana's place, nothing private in what is sent, and
  nothing of the factory waits for Grafana or reads from it. GitHub stays the record.
- The job logs are public. Neither the key nor the user and key as HTTP Basic encodes them are printed, also when Grafana's answer or an error
  of the connection holds them: `***` takes their place.
- The test that runs the spec, `TestSpec` in `internal/pillars`, names this change too, beside the one it names today. The code of the new
  sentences goes where that of the other sentences about the pillars is at the time of the build.
- The sentences above are in `openspec/specs/glossary.md` already, added together with this proposal.
- **After the merge, by hand:** one run with `--send` and our key, once the key may write metrics. It is the first time that Grafana's real
  answer is seen.

Not in this change: the key's right to write metrics, the workflow that runs the command every day, the dashboard, and keeping the numbers for longer
than the 14 days of our plan.
