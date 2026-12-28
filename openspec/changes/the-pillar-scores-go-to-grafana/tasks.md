# Tasks

The scenarios are those that this change adds to the spec `pillar-scores`, and run as tests.

## 1. What Grafana gets

- [ ] 1.1 Scenario "The scores of a week are sent"
- [ ] 1.2 The whole request, with its address, headers and body, is as the proposal's "What is sent" says, for the counts 329 of 375, 4 of 10,
  28 of 70, 0 of 375 and 63 of 204, in the order of the output. Also when `GRAFANA_OTLP_URL` ends in a slash
- [ ] 1.3 Scenario "What isn't measured has no score in Grafana", also for a week without a pull request: its counts are sent as 0, and
  neither gauge of scores is in the request
- [ ] 1.4 Scenario "Nobody asked to send"
- [ ] 1.5 Scenario "GitHub refuses and nothing is sent"
- [ ] 1.6 Scenario "A metric is counted in a new way", where the other metrics have the marks that stand beside them in the code

## 2. When it isn't sent

- [ ] 2.1 Scenario "Grafana refuses the key", also for a body that isn't JSON, for a status of 503, and for a body with the user and key as HTTP
  Basic encodes them, which aren't printed either
- [ ] 2.2 Scenario "Grafana takes only some of the numbers". A body with the status 200 that is neither empty nor JSON fails too, and an empty body,
  `{}` and `{"partialSuccess": {}}` don't
- [ ] 2.3 Scenario "Grafana is down"
- [ ] 2.4 Scenario "An earlier week can't be sent", also when the end is the present moment, and with the end before `--send` as well as after it
- [ ] 2.5 Scenario "A setting for Grafana is missing", also for each of the other two, and for all three, which are then all named. Without
  `--send` none of them is needed

## 3. Documentation

- [ ] 3.1 The section "Score the pillars" in `docs/usage.md` says how to send the scores, which settings that needs, that only the week that ends now can
  be sent, what happens when Grafana refuses, the names of the gauges and their attributes, and when a metric's mark goes up. It no
  longer says that the command only reads
