package pillars //nolint:testpackage // it tests what the package keeps to itself

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Scenario: The scores of a week are sent (spec pillar-scores), the whole request for the counts of the proposal's example.
func TestRequestAsTheProposalShowsIt(t *testing.T) {
	end := mustTime(weekEnd)
	got, err := json.Marshal(payload(end, exampleMetrics()))
	if err != nil {
		t.Fatal(err)
	}
	var tree struct {
		ResourceMetrics []struct {
			Resource     map[string]any
			ScopeMetrics []struct {
				Scope   map[string]string
				Metrics []map[string]any
			}
		}
	}
	if err := json.Unmarshal(got, &tree); err != nil {
		t.Fatal(err)
	}
	rm := tree.ResourceMetrics[0]
	if b, _ := json.Marshal(rm.Resource); string(b) != `{"attributes":[{"key":"service.name","value":{"stringValue":"pillars"}}]}` {
		t.Errorf("resource = %s", b)
	}
	sm := rm.ScopeMetrics[0]
	if sm.Scope["name"] != "loom" || len(sm.Metrics) != 4 {
		t.Fatalf("scope %v with %d gauges", sm.Scope, len(sm.Metrics))
	}
	var names []string
	for _, m := range sm.Metrics {
		names = append(names, m["name"].(string))
		if _, ok := m["unit"]; ok {
			t.Errorf("%v has a unit", m["name"])
		}
	}
	if want := "pillar_metric_good_cases pillar_metric_all_cases pillar_metric_score pillar_score"; strings.Join(names, " ") != want {
		t.Errorf("gauges %q, want %q", names, want)
	}
	// Good cases: 329, 4, 28, 0, 63 in the order of the output, each at the end of the week.
	if !strings.Contains(string(got), `"timeUnixNano":"`+nanos(weekEnd)+`","asDouble":329,"attributes":[{"key":"pillar","value":{"stringValue":"Define and enforce the qualities you care about"}},{"key":"metric","value":{"stringValue":"Work leads back to a Story"}},{"key":"counting","value":{"stringValue":"`+fmt.Sprint(metricDefs[1].Counting)+`"}}]`) {
		t.Errorf("the first data point is not as the proposal shows it: %s", got)
	}
	order := func(gauge string) (values []float64) {
		for _, m := range sm.Metrics {
			if m["name"] == gauge {
				for _, d := range m["gauge"].(map[string]any)["dataPoints"].([]any) {
					values = append(values, d.(map[string]any)["asDouble"].(float64))
				}
			}
		}
		return
	}
	for gauge, want := range map[string][]float64{
		"pillar_metric_good_cases": {329, 4, 28, 0, 63}, "pillar_metric_all_cases": {375, 10, 70, 375, 204},
		"pillar_metric_score": {4, 2, 2, 1, 2}, "pillar_score": {4, 2, 1, 2},
	} {
		if got := order(gauge); fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s = %v, want %v", gauge, got, want)
		}
	}
}

func TestSentRequest(t *testing.T) {
	for _, slash := range []string{"", "/", "//"} {
		w := newWorld()
		w.add("loom#1", true, "2026-12-26T09:00:00Z")
		w.grafana.prefix = "/otlp" + slash
		o := w.run(t, weekEnd, "--send")
		reqs := w.grafana.requests()
		if o.code != 0 || len(reqs) != 1 {
			t.Fatalf("exit code %d, error %q, %d requests", o.code, o.stderr, len(reqs))
		}
		r := reqs[0]
		if r.method != "POST" || r.path != "/otlp/v1/metrics" || r.contentType != "application/json" || !r.hasAuth ||
			r.user != grafanaUser || r.key != grafanaKey {
			t.Errorf("slash %q: request %+v", slash, r)
		}
	}
}

// Scenario: What isn't measured has no score in Grafana (spec pillar-scores), for a week without a pull request.
func TestWeekWithoutPullRequests(t *testing.T) {
	w := newWorld()
	o := w.run(t, weekEnd, "--send")
	if o.code != 0 {
		t.Fatalf("exit code %d, error %q", o.code, o.stderr)
	}
	all, err := w.grafana.points()
	if err != nil {
		t.Fatal(err)
	}
	if len(all["pillar_metric_good_cases"]) != 6 || len(all["pillar_metric_all_cases"]) != 6 {
		t.Errorf("counts: %v", all)
	}
	for _, p := range all["pillar_metric_all_cases"] {
		if p.value != 0 {
			t.Errorf("%v isn't 0", p)
		}
	}
	if len(all["pillar_metric_score"]) != 0 || len(all["pillar_score"]) != 0 {
		t.Errorf("scores were sent: %v", all)
	}
}

// Scenario: Grafana refuses the key (spec pillar-scores), also for a body that isn't JSON, for a status of 503, and for a body with
// the user and key as HTTP Basic encodes them. Scenario: Grafana takes only some of the numbers, with the answers that count as taken.
func TestGrafanaAnswers(t *testing.T) {
	basic := base64.StdEncoding.EncodeToString([]byte(grafanaUser + ":" + grafanaKey))
	for _, c := range []struct {
		status int
		body   string
		fails  string // empty: the numbers were taken
	}{
		{403, `{"message": "a-grafana-key has no right"}`, "has no right"},
		{403, "plain text, " + grafanaKey, "plain text"},
		{503, "unavailable", "503"},
		{401, "Basic " + basic, "401"},
		{200, "not JSON", "not JSON"},
		{200, "[1]", "[1]"},
		{200, `{"partialSuccess": {"rejectedDataPoints": "2", "errorMessage": "sample too old"}}`, "sample too old"},
		{200, `{"partialSuccess": {"rejectedDataPoints": 2, "errorMessage": "sample too old"}}`, "sample too old"},
		{200, "", ""}, {200, "{}", ""}, {200, `{"partialSuccess": {}}`, ""},
		{200, `{"partialSuccess": {"rejectedDataPoints": "0"}}`, ""},
	} {
		w := newWorld()
		w.add("loom#1", true, "2026-12-26T09:00:00Z")
		w.grafana.status, w.grafana.body = c.status, c.body
		o := w.run(t, weekEnd, "--send")
		plain := w.run(t, weekEnd, weekEnd)
		if c.fails == "" {
			if o.code != 0 || o.stderr != "" {
				t.Errorf("%d %q: exit code %d, error %q", c.status, c.body, o.code, o.stderr)
			}
			continue
		}
		if o.code != 1 || o.stdout != plain.stdout || !strings.Contains(o.stderr, c.fails) {
			t.Errorf("%d %q: exit code %d, error %q; want 1 and %q", c.status, c.body, o.code, o.stderr, c.fails)
		}
		for _, secret := range []string{grafanaKey, basic} {
			if strings.Contains(o.stdout, secret) || strings.Contains(o.stderr, secret) {
				t.Errorf("%d %q: %q is printed", c.status, c.body, secret)
			}
		}
		if n := len(w.grafana.requests()); n != 1 {
			t.Errorf("%d %q: the request was sent %d times", c.status, c.body, n)
		}
	}
}

// Scenario: An earlier week can't be sent (spec pillar-scores), also when the end is the present moment, and with the end before
// --send as well as after it.
func TestSendWithAnEnd(t *testing.T) {
	w := newWorld()
	for _, args := range [][]string{{"--send", weekEnd}, {weekEnd, "--send"}, {"--send", "2027-01-01T00:00:00Z"}} {
		o := w.run(t, "2027-01-01T00:00:00Z", args...)
		if o.code != 2 || o.stdout != "" || !strings.Contains(o.stderr, "only the week that ends now can be sent") {
			t.Errorf("%q: exit code %d, output %q, error %q", args, o.code, o.stdout, o.stderr)
		}
	}
	if w.asked.Load() != 0 || len(w.grafana.requests()) != 0 {
		t.Error("GitHub or Grafana was asked")
	}
}

// Scenario: A setting for Grafana is missing (spec pillar-scores), also for each of the other two, and for all three. Without
// --send none of them is needed.
func TestMissingSettings(t *testing.T) {
	for _, missing := range [][]string{{"GRAFANA_OTLP_URL"}, {"GRAFANA_OTLP_USER"}, {"GRAFANA_KEY"}, grafanaSettings} {
		w := newWorld()
		w.grafana.missing = missing
		o := w.run(t, weekEnd, "--send")
		if o.code != 2 || o.stdout != "" {
			t.Errorf("%v: exit code %d, output %q", missing, o.code, o.stdout)
		}
		for _, name := range grafanaSettings {
			if named := strings.Contains(o.stderr, name); named != (len(missing) == 3 || missing[0] == name) {
				t.Errorf("%v: error %q, named %s: %v", missing, o.stderr, name, named)
			}
		}
		if w.asked.Load() != 0 {
			t.Errorf("%v: GitHub was asked", missing)
		}
		if o := w.run(t, weekEnd, weekEnd); o.code != 0 {
			t.Errorf("%v: without --send exit code %d, error %q", missing, o.code, o.stderr)
		}
	}
}

func TestNotSentWithoutAsking(t *testing.T) {
	w := newWorld()
	w.run(t, weekEnd, weekEnd)
	if n := len(w.grafana.requests()); n != 0 {
		t.Errorf("Grafana got %d requests", n)
	}
}

// Scenario: Grafana refuses the key (spec pillar-scores), for a redirect: it is a refusal, and is not followed.
func TestGrafanaRedirectIsRefusal(t *testing.T) {
	w := newWorld()
	w.add("loom#1", true, "2026-12-26T09:00:00Z")
	w.grafana.status, w.grafana.redirect = 302, true
	o := w.run(t, weekEnd, "--send")
	plain := w.run(t, weekEnd, weekEnd)
	if o.code != 1 || o.stdout != plain.stdout || !strings.Contains(o.stderr, "302") {
		t.Errorf("exit code %d, error %q; want 1 and the status 302", o.code, o.stderr)
	}
	if n := len(w.grafana.requests()); n != 1 {
		t.Errorf("%d requests, want 1", n)
	}
}
