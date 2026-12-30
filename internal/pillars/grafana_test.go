package pillars //nolint:testpackage // it tests what the package keeps to itself

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"sync"
	"testing"
)

// This file is a stand-in for Grafana's OTLP gateway, as the proposal of the change the-pillar-scores-go-to-grafana describes
// it. Our key hasn't been tried against the real one.

const (
	grafanaKey  = "a-grafana-key"
	grafanaUser = "123456"
)

type grafanaRequest struct {
	method, path, contentType, user, key string
	hasAuth                              bool
	body                                 string
}

type grafanaStub struct {
	status   int
	body     string
	down     bool
	missing  []string // settings that the environment lacks
	prefix   string   // added to the address, such as a slash
	redirect bool     // answers every request but one for /target with a redirect to it

	mu   sync.Mutex
	got  []grafanaRequest
	addr string
}

func newGrafana() *grafanaStub { return &grafanaStub{status: 200, body: "{}"} }

func (g *grafanaStub) requests() []grafanaRequest {
	g.mu.Lock()
	defer g.mu.Unlock()
	return slices.Clone(g.got)
}

// env starts the stand-in, when it isn't started, and gives the environment with Grafana's settings.
func (g *grafanaStub) env(t *testing.T) map[string]string {
	if g.addr == "" {
		srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			user, key, ok := r.BasicAuth()
			g.mu.Lock()
			g.got = append(g.got, grafanaRequest{r.Method, r.URL.Path, r.Header.Get("Content-Type"), user, key, ok, string(b)})
			g.mu.Unlock()
			if g.redirect && r.URL.Path != "/target" {
				rw.Header().Set("Location", "/target")
			}
			rw.WriteHeader(g.status)
			io.WriteString(rw, g.body)
		}))
		g.addr = srv.URL
		if g.down {
			srv.Close()
		} else {
			t.Cleanup(srv.Close)
		}
	}
	env := map[string]string{"GRAFANA_OTLP_URL": g.addr + g.prefix, "GRAFANA_OTLP_USER": grafanaUser, "GRAFANA_KEY": grafanaKey}
	for _, name := range g.missing {
		delete(env, name)
	}
	return env
}

// points gives the data points of the one request that Grafana got, by gauge: the attributes and the value and time.
type point struct {
	attrs map[string]string
	value float64
	time  string
	unit  bool
}

func (g *grafanaStub) points() (map[string][]point, error) {
	reqs := g.requests()
	if len(reqs) != 1 {
		return nil, fmt.Errorf("Grafana got %d requests, want 1", len(reqs))
	}
	var body struct {
		ResourceMetrics []struct {
			ScopeMetrics []struct {
				Metrics []struct {
					Name  string
					Unit  *string
					Gauge struct {
						DataPoints []struct {
							TimeUnixNano string
							AsDouble     float64
							Attributes   []struct {
								Key   string
								Value struct{ StringValue string }
							}
						}
					}
				}
			}
		}
	}
	if err := json.Unmarshal([]byte(reqs[0].body), &body); err != nil {
		return nil, err
	}
	out := map[string][]point{}
	for _, rm := range body.ResourceMetrics {
		for _, sm := range rm.ScopeMetrics {
			for _, m := range sm.Metrics {
				for _, d := range m.Gauge.DataPoints {
					p := point{attrs: map[string]string{}, value: d.AsDouble, time: d.TimeUnixNano, unit: m.Unit != nil}
					for _, a := range d.Attributes {
						p.attrs[a.Key] = a.Value.StringValue
					}
					out[m.Name] = append(out[m.Name], p)
				}
			}
		}
	}
	return out, nil
}

func pillarOfMetric(name string) string {
	for _, m := range metricDefs {
		if m.Name == name {
			return m.Pillar
		}
	}
	return ""
}

// find gives the points of the gauge for the attribute, with its value.
func find(all map[string][]point, gauge, key, value string) []point {
	var found []point
	for _, p := range all[gauge] {
		if p.attrs[key] == value {
			found = append(found, p)
		}
	}
	return found
}

// gets checks that for each gauge there is one data point of the metric with that value, or none when the value is empty.
func (g *grafanaStub) gets(metricName, at string, want map[string]string) error {
	all, err := g.points()
	if err != nil {
		return err
	}
	pillar := pillarOfMetric(metricName)
	for gauge, value := range want {
		found := find(all, gauge, "metric", metricName)
		if value == "" {
			if len(found) != 0 {
				return fmt.Errorf("%s has a score for %q", gauge, metricName)
			}
			continue
		}
		n, _ := strconv.ParseFloat(value, 64)
		if len(found) != 1 || found[0].value != n || found[0].attrs["pillar"] != pillar || found[0].time != nanos(at) || found[0].unit {
			return fmt.Errorf("%s for %q is %+v, want %v of the pillar %q at %s", gauge, metricName, found, n, pillar, at)
		}
	}
	return nil
}

func (g *grafanaStub) pillarGets(pillarName, at, want string) error {
	all, err := g.points()
	if err != nil {
		return err
	}
	found := find(all, "pillar_score", "pillar", pillarName)
	if want == "" {
		if len(found) != 0 {
			return fmt.Errorf("Grafana got %+v for the pillar %q, want none", found, pillarName)
		}
		return nil
	}
	n, _ := strconv.ParseFloat(want, 64)
	if len(found) != 1 || found[0].value != n || found[0].time != nanos(at) || len(found[0].attrs) != 1 {
		return fmt.Errorf("Grafana got %+v for the pillar %q, want %v at %s", found, pillarName, n, at)
	}
	return nil
}

func (g *grafanaStub) counting(metricName, mark string) error {
	all, err := g.points()
	if err != nil {
		return err
	}
	n := 0
	for gauge, ps := range all {
		for _, p := range ps {
			if p.attrs["metric"] == metricName {
				n++
				if p.attrs["counting"] != mark {
					return fmt.Errorf("%s of %q has the way of counting %q, want %q", gauge, metricName, p.attrs["counting"], mark)
				}
			}
		}
	}
	if n == 0 {
		return fmt.Errorf("Grafana got no number of %q", metricName)
	}
	return nil
}

func nanos(at string) string { return strconv.FormatInt(mustTime(at).UnixNano(), 10) }
