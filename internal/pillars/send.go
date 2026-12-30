package pillars

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// grafanaTimeout is how long Grafana has to answer before it counts as not reached.
const grafanaTimeout = time.Minute

// settings of Grafana's OTLP gateway, in the order in which a missing one is named.
var grafanaSettings = []string{"GRAFANA_OTLP_URL", "GRAFANA_OTLP_USER", "GRAFANA_KEY"}

// OpenTelemetry's JSON for a request with gauges.
type (
	otlpValue struct {
		StringValue string `json:"stringValue"`
	}
	otlpAttribute struct {
		Key   string    `json:"key"`
		Value otlpValue `json:"value"`
	}
	otlpPoint struct {
		TimeUnixNano string          `json:"timeUnixNano"`
		AsDouble     float64         `json:"asDouble"`
		Attributes   []otlpAttribute `json:"attributes"`
	}
	otlpGauge struct {
		DataPoints []otlpPoint `json:"dataPoints"`
	}
	otlpMetric struct {
		Name  string    `json:"name"`
		Gauge otlpGauge `json:"gauge"`
	}
	otlpScope struct {
		Name string `json:"name"`
	}
	otlpScopeMetrics struct {
		Scope   otlpScope    `json:"scope"`
		Metrics []otlpMetric `json:"metrics"`
	}
	otlpResource struct {
		Attributes []otlpAttribute `json:"attributes"`
	}
	otlpResourceMetrics struct {
		Resource     otlpResource       `json:"resource"`
		ScopeMetrics []otlpScopeMetrics `json:"scopeMetrics"`
	}
	otlpRequest struct {
		ResourceMetrics []otlpResourceMetrics `json:"resourceMetrics"`
	}
)

func attr(key, value string) otlpAttribute { return otlpAttribute{key, otlpValue{value}} }

// payload is the request for Grafana: the gauges of the metrics and pillars at the time end, in the order of the output.
// A gauge without a data point is left out.
func payload(end time.Time, metrics []metric) otlpRequest {
	at := strconv.FormatInt(end.UnixNano(), 10)
	var good, all, score, pillars otlpGauge
	for _, m := range metrics {
		attrs := []otlpAttribute{attr("pillar", m.Pillar), attr("metric", m.Name), attr("counting", strconv.Itoa(m.Counting))}
		good.DataPoints = append(good.DataPoints, otlpPoint{at, float64(m.Good), attrs})
		all.DataPoints = append(all.DataPoints, otlpPoint{at, float64(m.All), attrs})
		if m.measured() {
			score.DataPoints = append(score.DataPoints, otlpPoint{at, float64(m.score()), attrs})
		}
	}
	for _, p := range pillarOrder {
		text, _ := pillarScore(metrics, p)
		if v, err := strconv.ParseFloat(text, 64); err == nil {
			pillars.DataPoints = append(pillars.DataPoints, otlpPoint{at, v, []otlpAttribute{attr("pillar", p)}})
		}
	}
	var list []otlpMetric
	for _, g := range []struct {
		name  string
		gauge otlpGauge
	}{{"pillar_metric_good_cases", good}, {"pillar_metric_all_cases", all}, {"pillar_metric_score", score}, {"pillar_score", pillars}} {
		if len(g.gauge.DataPoints) > 0 {
			list = append(list, otlpMetric{g.name, g.gauge})
		}
	}
	return otlpRequest{[]otlpResourceMetrics{{
		Resource:     otlpResource{[]otlpAttribute{attr("service.name", "pillars")}},
		ScopeMetrics: []otlpScopeMetrics{{otlpScope{"loom"}, list}},
	}}}
}

// send sends the scores to Grafana once. The error never holds the key, nor the user and key as HTTP Basic encodes them.
//
//nolint:staticcheck // Grafana is a name
func send(getenv func(string) string, end time.Time, metrics []metric) error {
	url, user, key := getenv("GRAFANA_OTLP_URL"), getenv("GRAFANA_OTLP_USER"), getenv("GRAFANA_KEY")
	hide := func(err error) error {
		text := err.Error()
		for _, secret := range []string{base64.StdEncoding.EncodeToString([]byte(user + ":" + key)), key} {
			if secret != "" {
				text = strings.ReplaceAll(text, secret, "***")
			}
		}
		return errors.New(text)
	}
	body, err := json.Marshal(payload(end, metrics))
	if err != nil {
		return hide(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), grafanaTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(url, "/")+"/v1/metrics", bytes.NewReader(body))
	if err != nil {
		return hide(fmt.Errorf("Grafana couldn't be reached: %w", err))
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(user, key)
	resp, err := (&http.Client{
		Timeout:       grafanaTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}).Do(req)
	if err != nil {
		return hide(fmt.Errorf("Grafana couldn't be reached: %w", err))
	}
	defer resp.Body.Close()
	answer, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return hide(fmt.Errorf("Grafana couldn't be reached: %w", err))
	}
	return hide2(checkAnswer(resp.StatusCode, answer), hide)
}

func hide2(err error, hide func(error) error) error {
	if err == nil {
		return nil
	}
	return hide(err)
}

// checkAnswer checks Grafana's answer: the numbers were taken only with the status 200 and none rejected.
//
//nolint:staticcheck // Grafana is a name
func checkAnswer(status int, body []byte) error {
	text := strings.TrimSpace(string(body))
	if status != http.StatusOK {
		return fmt.Errorf("Grafana refused the scores, status %d: %s", status, text)
	}
	if text == "" {
		return nil
	}
	var answer any
	if err := json.Unmarshal(body, &answer); err != nil {
		return fmt.Errorf("Grafana answered with the status 200 and a body that isn't JSON, so it is not known what it took: %s", text)
	}
	object, ok := answer.(map[string]any)
	if !ok {
		return fmt.Errorf("Grafana answered with the status 200 and JSON that isn't an object, so it is not known what it took: %s", text)
	}
	partial, ok := object["partialSuccess"].(map[string]any)
	if !ok {
		return nil
	}
	var rejected float64
	switch v := partial["rejectedDataPoints"].(type) {
	case string:
		n, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return fmt.Errorf("Grafana answered with rejectedDataPoints %q, so it is not known what it took: %s", v, text)
		}
		rejected = n
	case float64:
		rejected = v
	}
	if rejected > 0 {
		message, _ := partial["errorMessage"].(string)
		return fmt.Errorf("Grafana rejected %v data points: %s", rejected, message)
	}
	return nil
}
