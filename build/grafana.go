package build

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// Grafana is where a flow sends its runs: the OTLP gateway of Grafana Cloud's trace store. It is off when the address is empty.
type Grafana struct {
	URL    string // the gateway's address, such as https://otlp-gateway-prod-eu-west-0.grafana.net/otlp
	User   string // the instance's ID
	Key    string // the key that may write traces; never logged
	Client *http.Client
}

// sendType is the name of the local Activity that sends a span. A local one is no bar on Temporal's page.
const sendType = "SendToGrafana"

// Span is one run, as a flow tells Grafana of it: a step's run, or the flow itself.
type Span struct {
	Name     string
	TraceID  string // 32 hex digits: the same for everything about one issue
	SpanID   string // 16 hex digits
	ParentID string // the flow's span; empty for the flow
	Start    time.Time
	End      time.Time
	Failed   bool
	Message  string            // why it failed
	Links    map[string]string // by attribute name: the run, the pull request
	Plain    map[string]string // other attributes
}

// traceOf gives the trace of an issue: all flows on the issue, whenever they run, share it.
func traceOf(c Change) string {
	sum := sha256.Sum256([]byte("trace tunnel49/" + c.String()))
	return hex.EncodeToString(sum[:16])
}

// spanID gives a span's ID from what makes it unique.
func spanID(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:8])
}

// flowSpan is the ID of the span of the flow that ctx belongs to.
func flowSpan(ctx workflow.Context) string {
	return spanID("flow", workflow.GetInfo(ctx).WorkflowExecution.RunID)
}

// send tells Grafana of a span, once. Whatever goes wrong is the Activity's to log: it never changes how a flow ends.
func send(ctx workflow.Context, s Span) {
	uncancelled, done := workflow.NewDisconnectedContext(ctx)
	defer done()
	local := workflow.WithLocalActivityOptions(uncancelled, workflow.LocalActivityOptions{
		StartToCloseTimeout: 15 * time.Second,
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 1},
	})
	_ = workflow.ExecuteLocalActivity(local, sendType, s).Get(uncancelled, nil)
}

// stepSpan is the span of a step's run that began at start and has ended now, with err when it didn't succeed. id is the
// run's ID, 0 when none was started, and pull the link to the pull request, if there is one.
func stepSpan(ctx workflow.Context, s Step, id int64, start time.Time, err error, pull string) Span {
	sp := Span{
		Name:     s.title(),
		TraceID:  traceOf(s.Change),
		ParentID: flowSpan(ctx),
		Start:    start,
		End:      workflow.Now(ctx),
		Links:    map[string]string{},
		Plain:    map[string]string{"loom.step": s.Name, "loom.repository": s.Change.Repository, "loom.issue": strconv.Itoa(s.Change.Issue)},
	}
	sp.SpanID = spanID("step", workflow.GetInfo(ctx).WorkflowExecution.RunID, s.Name, strconv.FormatInt(id, 10), strconv.FormatInt(start.UnixNano(), 10))
	if id != 0 {
		sp.Links["loom.run"] = runURL(id)
	}
	if pull == "" && s.Pull > 0 {
		pull = s.Link
	}
	if pull != "" {
		sp.Links["loom.pull_request"] = pull
	}
	if err != nil {
		sp.Failed, sp.Message = true, Reason(err)
	}
	return sp
}

// Reporting gives a flow that, once the flow has ended, sends the flow itself to Grafana as the span that the spans of its
// steps belong to. It ends as the flow does.
func Reporting(flow Flow) Flow {
	return func(ctx workflow.Context, c Change) (Built, error) {
		start := workflow.Now(ctx)
		built, err := flow(ctx, c)
		sp := Span{
			Name:    workflow.GetInfo(ctx).WorkflowType.Name + " " + c.String(),
			TraceID: traceOf(c),
			SpanID:  flowSpan(ctx),
			Start:   start,
			End:     workflow.Now(ctx),
			Links:   map[string]string{},
			Plain: map[string]string{"loom.flow": workflow.GetInfo(ctx).WorkflowType.Name,
				"loom.repository": c.Repository, "loom.issue": strconv.Itoa(c.Issue)},
		}
		if built.Run != "" {
			sp.Links["loom.run"] = built.Run
		}
		if built.PullRequest != "" {
			sp.Links["loom.pull_request"] = built.PullRequest
		}
		if err != nil {
			sp.Failed, sp.Message = true, Reason(err)
		}
		send(ctx, sp)
		return built, err
	}
}

// SendToGrafana sends a span to Grafana. It never fails, so that Grafana can't change how a flow ends; what goes wrong is
// logged without the key.
func (a *Activities) SendToGrafana(ctx context.Context, s Span) error {
	if err := a.Grafana.send(ctx, s); err != nil {
		activity.GetLogger(ctx).Warn("Grafana didn't take the span", "Span", s.Name, "Error", err.Error())
	}
	return nil
}

func (g Grafana) send(ctx context.Context, s Span) error {
	if g.URL == "" {
		return nil
	}
	body, err := json.Marshal(s.otlp())
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(g.URL, "/")+"/v1/traces", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("the address is wrong")
	}
	req.SetBasicAuth(g.User, g.Key)
	req.Header.Set("Content-Type", "application/json")
	client := g.Client
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("no answer: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("answered %d", res.StatusCode)
	}
	return nil
}

type otlpValue struct {
	String string `json:"stringValue"`
}
type otlpAttribute struct {
	Key   string    `json:"key"`
	Value otlpValue `json:"value"`
}

// otlp gives the span as the body of an OTLP/HTTP request in JSON.
func (s Span) otlp() map[string]any {
	var attrs []otlpAttribute
	for _, m := range []map[string]string{s.Plain, s.Links} {
		for k, v := range m {
			attrs = append(attrs, otlpAttribute{k, otlpValue{v}})
		}
	}
	slices.SortFunc(attrs, func(a, b otlpAttribute) int { return strings.Compare(a.Key, b.Key) })
	status := map[string]any{"code": 1}
	if s.Failed {
		status = map[string]any{"code": 2, "message": s.Message}
	}
	span := map[string]any{
		"traceId": s.TraceID, "spanId": s.SpanID, "name": s.Name, "kind": 1,
		"startTimeUnixNano": strconv.FormatInt(s.Start.UnixNano(), 10),
		"endTimeUnixNano":   strconv.FormatInt(s.End.UnixNano(), 10),
		"attributes":        attrs, "status": status,
	}
	if s.ParentID != "" {
		span["parentSpanId"] = s.ParentID
	}
	return map[string]any{"resourceSpans": []any{map[string]any{
		"resource": map[string]any{"attributes": []otlpAttribute{{"service.name", otlpValue{"loom-build"}}}},
		"scopeSpans": []any{map[string]any{
			"scope": map[string]any{"name": "loom/build"},
			"spans": []any{span},
		}},
	}}}
}
