package build

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// grafanaType is the name of the Activity that sends spans to Grafana, which Temporal's page shows as the name of its bar.
const grafanaType = "Send it to Grafana"

// The services that Grafana colours spans by.
const (
	serviceFlow = "flow"
	serviceStep = "step"
	servicePull = "pull request"
)

// grafanaLimit is how long one request, with its tries, may take.
const grafanaLimit = time.Minute

// Grafana is where a flow sends its runs: Grafana Cloud's OTLP gateway. The settings come from the job's environment, and
// only the Activity holds them, so that the key is in nothing that Temporal keeps.
type Grafana struct {
	URL  string // GRAFANA_OTLP_URL, such as https://otlp-gateway-prod-eu-west-2.grafana.net/otlp
	User string // GRAFANA_OTLP_USER, a number
	Key  string // GRAFANA_KEY
	// Warn is called with what the run page says, at most once in the life of the Activities. Nothing when nil.
	Warn func(string)
	// Client sends the requests; a client that gives up after 20 seconds when nil.
	Client *http.Client
}

// Span is what a flow sends of one step, of the opening of a pull request or of itself.
type Span struct {
	Service  string // serviceFlow, serviceStep or servicePull
	Name     string
	Trace    string // 32 hexadecimal digits
	ID       string // 16
	Parent   string // 16, or empty for the flow's span
	Start    time.Time
	End      time.Time
	Failed   bool
	Reason   string `json:",omitempty"` // why it failed
	Link     string `json:",omitempty"`
	Change   string
	Title    *string `json:",omitempty"` // the title of the change's issue: nil before GitHub was asked, empty when it gave none
	Findings *Count  `json:",omitempty"` // of a review
	Theme    *string `json:",omitempty"` // of a span of service serviceTheme: the Theme's title; nil for work in no Theme
	At       int64   `json:",omitempty"` // of such a span: the step's start in milliseconds since 1970
	Pillar   *string `json:",omitempty"` // of a span of service servicePillar: the principle; nil for work for none
	Position int     `json:",omitempty"` // of such a span: 1 to 9 when Pillar is one of the nine

	run  int64 // the GitHub run of a step's span
	held bool  // a review's span that waits for its findings to be counted, and isn't sent before
}

// digest gives the first n bytes of the hash of parts as hexadecimal digits. The same parts always give the same ID, so
// that a request that is sent twice adds nothing.
func digest(n int, parts ...any) string {
	sum := sha256.Sum256([]byte(fmt.Sprint(parts...)))
	return hex.EncodeToString(sum[:n])
}

// traceOf is the ID of the trace of all flows that worked on an issue.
func traceOf(c Change) string { return digest(16, "trace ", c.Repository, "#", c.Issue) }

// tracker collects the spans of one flow until they are sent. It lives in the flow's memory only.
type tracker struct {
	change  Change
	flow    string
	id      string
	spans   []*Span
	n       int     // steps that have no run, so far
	stopped bool    // Grafana can't be used: no more is sent
	title   *string // of the issue, as the first request found it; nil before that
	sending bool    // a request is on its way: the next waits for it, so that they don't race for the title
}

type trackerKey struct{}

func trackerOf(ctx workflow.Context) *tracker {
	t, _ := ctx.Value(trackerKey{}).(*tracker)
	return t
}

// traced has a flow send its runs to Grafana: the spans of its steps as they end, and its own when it has ended.
func traced(flow Flow, name string) Flow {
	return func(ctx workflow.Context, c Change) (Built, error) {
		info := workflow.GetInfo(ctx).WorkflowExecution
		t := &tracker{change: c, flow: name, id: digest(8, "flow ", info.ID, "/", info.RunID)}
		ctx = workflow.WithValue(ctx, trackerKey{}, t)
		began := workflow.Now(ctx)
		built, err := flow(ctx, c)
		span := &Span{Service: serviceFlow, Name: name + " " + c.String(), Trace: traceOf(c), ID: t.id,
			Start: began, End: workflow.Now(ctx), Change: c.String()}
		if err != nil {
			span.Failed, span.Reason = true, Reason(err)
		}
		t.settle(0)
		t.spans = append(t.spans, span)
		t.flush(ctx)
		return built, err
	}
}

// step records the span of a step's run, which has ended: id is its GitHub run, or 0 when none was started.
func (t *tracker) step(s Step, id int64, began, ended time.Time, err error) {
	if t == nil {
		return
	}
	span := &Span{Service: serviceStep, Name: s.Name, Trace: traceOf(t.change), Parent: t.id,
		Start: began, End: ended, Change: t.change.String(), run: id, held: s.counted && id != 0 && err == nil}
	if id != 0 {
		span.ID, span.Link = digest(8, "step ", id), runURL(id)
	} else {
		t.n++
		span.ID = digest(8, "step ", t.id, "/", s.Name, "/", t.n)
	}
	if err != nil {
		span.Failed, span.Reason = true, Reason(err)
	}
	t.spans = append(t.spans, span)
}

// opened records that the run opened a pull request, at the time its step ended.
func (t *tracker) opened(run int64, pr PullRequest) {
	if t == nil {
		return
	}
	i := slices.IndexFunc(t.spans, func(s *Span) bool { return s.run == run && s.Service == serviceStep })
	if i < 0 {
		return
	}
	at := t.spans[i].End
	t.spans = append(t.spans, &Span{Service: servicePull, Name: fmt.Sprintf("PR %d opened", pr.Number),
		Trace: traceOf(t.change), ID: digest(8, "pull request ", run), Parent: t.id, Start: at, End: at,
		Link: pr.url(), Change: t.change.String()})
}

// found records what the review of a run found.
func (t *tracker) found(run int64, c Count) {
	if t == nil {
		return
	}
	for _, s := range t.spans {
		if s.run == run && s.Service == serviceStep {
			s.Findings = &c
			s.held = false
		}
	}
}

// settle lets the spans of a review's run go out, with the findings they have. A run of 0 settles all.
func (t *tracker) settle(run int64) {
	if t == nil {
		return
	}
	for _, s := range t.spans {
		if run == 0 || s.run == run {
			s.held = false
		}
	}
}

// flush sends the spans that are new since the last request, except those of reviews whose findings aren't counted yet.
// Flows that run reviews side by side call it at any time: each span goes out once, and a request waits for the one before
// it. It goes on when the flow is cancelled, and it never fails: when Grafana can't be used, the Activity says so on the
// run page, and nothing more is sent.
func (t *tracker) flush(ctx workflow.Context) {
	if t == nil {
		return
	}
	uncancelled, done := workflow.NewDisconnectedContext(ctx)
	defer done()
	_ = workflow.Await(uncancelled, func() bool { return !t.sending })
	if t.stopped {
		return
	}
	var sending []Span
	var kept []*Span
	for _, s := range t.spans {
		if s.held {
			kept = append(kept, s)
			continue
		}
		c := *s
		c.Title = t.title
		sending = append(sending, c)
	}
	if len(sending) == 0 {
		return
	}
	t.spans = kept // what comes meanwhile is added to these
	t.sending = true
	defer func() { t.sending = false }()
	once := workflow.WithActivityOptions(uncancelled, workflow.ActivityOptions{
		StartToCloseTimeout: 2 * time.Minute, // the Activity gives up after one
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 1},
	})
	var sent Sent
	err := workflow.ExecuteActivity(labelled(once, "Send "+t.change.String()+" to Grafana"), grafanaType, sending).Get(uncancelled, &sent)
	if err != nil || !sent.OK {
		t.stopped = true
	}
	t.title = sent.Title // kept in the flow, so that another job that goes on with it has the same
}

// grafanaWarned makes the warning appear once.
type grafanaWarned struct{ once sync.Once }

func (a *Activities) warn(text string) {
	a.warned.once.Do(func() {
		if a.Grafana.Warn != nil {
			a.Grafana.Warn(a.Grafana.redact(text))
		}
	})
}

// redact leaves the key out of text.
func (g Grafana) redact(text string) string {
	for _, secret := range []string{g.Key, base64.StdEncoding.EncodeToString([]byte(g.User + ":" + g.Key))} {
		if secret != "" {
			text = strings.ReplaceAll(text, secret, "***")
		}
	}
	return text
}

// Sent is what became of a request.
type Sent struct {
	OK    bool    // Grafana has the spans
	Title *string `json:",omitempty"` // the title they had, for the flow's next request
}

// SendToGrafana sends spans in one request and says whether Grafana has them. It never fails: without all the settings
// it sends nothing, and when Grafana refuses the request or can't be reached for a minute, it says so as a warning.
func (a *Activities) SendToGrafana(ctx context.Context, spans []Span) (Sent, error) {
	g := a.Grafana
	var missing []string
	for _, s := range []struct{ name, value string }{
		{"GRAFANA_OTLP_URL", g.URL}, {"GRAFANA_OTLP_USER", g.User}, {"GRAFANA_KEY", g.Key}} {
		if s.value == "" {
			missing = append(missing, s.name)
		}
	}
	if len(missing) == 3 {
		return Sent{}, nil
	}
	if len(missing) > 0 {
		a.warn("Grafana gets no runs: the setting " + strings.Join(missing, " and ") + " is missing")
		return Sent{}, nil
	}
	spans, title := a.withTitle(ctx, spans)
	body, err := json.Marshal(otlp(a.withPillars(ctx, a.withThemes(ctx, spans))))
	if err != nil {
		a.warn("Grafana gets no runs: " + err.Error())
		return Sent{}, nil
	}
	deadline := a.Clock.now().Add(grafanaLimit)
	var last string
	for wait := time.Second; ; wait *= 2 {
		status, text, err := g.post(ctx, body)
		retry := true
		switch {
		case err != nil:
			last = "it can't be reached: " + err.Error()
		case status/100 == 2:
			return Sent{OK: true, Title: title}, nil
		default:
			last = fmt.Sprintf("it answered %d: %s", status, text)
			retry = status >= 500 || status == http.StatusTooManyRequests || status == http.StatusRequestTimeout
		}
		if !retry || ctx.Err() != nil || a.Clock.now().Add(wait).After(deadline) || a.Clock.sleep(ctx, wait) != nil {
			break
		}
	}
	a.warn("Grafana didn't take the runs: " + last)
	return Sent{}, nil
}

// post sends the request once and gives the status and the start of the answer.
func (g Grafana) post(ctx context.Context, body []byte) (int, string, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(g.URL, "/")+"/v1/traces", bytes.NewReader(body))
	if err != nil {
		return 0, "", fmt.Errorf("the address is wrong: %s", g.redact(err.Error()))
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(g.User, g.Key)
	client := g.Client
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	res, err := client.Do(req)
	if err != nil {
		return 0, "", fmt.Errorf("%s", g.redact(err.Error()))
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 500))
	return res.StatusCode, g.redact(strings.TrimSpace(strings.ToValidUTF8(string(data), ""))), nil
}

// The OpenTelemetry JSON of a request.
type (
	otlpRequest struct {
		ResourceSpans []otlpResource `json:"resourceSpans"`
	}
	otlpResource struct {
		Resource   otlpAttributes `json:"resource"`
		ScopeSpans []otlpScope    `json:"scopeSpans"`
	}
	otlpAttributes struct {
		Attributes []otlpAttribute `json:"attributes"`
	}
	otlpAttribute struct {
		Key   string    `json:"key"`
		Value otlpValue `json:"value"`
	}
	otlpValue struct {
		String *string `json:"stringValue,omitempty"`
		Int    *string `json:"intValue,omitempty"` // 64-bit numbers are strings in JSON
	}
	otlpScope struct {
		Scope otlpName   `json:"scope"`
		Spans []otlpSpan `json:"spans"`
	}
	otlpName struct {
		Name string `json:"name"`
	}
	otlpSpan struct {
		Trace      string          `json:"traceId"`
		ID         string          `json:"spanId"`
		Parent     string          `json:"parentSpanId,omitempty"`
		Name       string          `json:"name"`
		Kind       int             `json:"kind"`
		Start      string          `json:"startTimeUnixNano"`
		End        string          `json:"endTimeUnixNano"`
		Attributes []otlpAttribute `json:"attributes"`
		Status     *otlpStatus     `json:"status,omitempty"`
	}
	otlpStatus struct {
		Message string `json:"message,omitempty"`
		Code    int    `json:"code"` // 2: error
	}
)

func text(key, value string) otlpAttribute { return otlpAttribute{key, otlpValue{String: &value}} }
func ptr(s string) *string                 { return &s }
func number(key string, n int) otlpAttribute {
	s := strconv.Itoa(n)
	return otlpAttribute{key, otlpValue{Int: &s}}
}

// otlp gives spans as one request, with a resource for each service.
func otlp(spans []Span) otlpRequest { //nolint:gocognit // older than the limit
	var req otlpRequest
	for _, service := range []string{serviceFlow, serviceStep, servicePull, serviceTheme, servicePillar} {
		var out []otlpSpan
		for _, s := range spans {
			if s.Service != service {
				continue
			}
			o := otlpSpan{Trace: s.Trace, ID: s.ID, Parent: s.Parent, Name: s.Name, Kind: 1,
				Start: strconv.FormatInt(s.Start.UnixNano(), 10), End: strconv.FormatInt(s.End.UnixNano(), 10),
				Attributes: []otlpAttribute{text("change", s.Change)}}
			if s.Title != nil && *s.Title != "" {
				o.Attributes = append(o.Attributes, text("title", *s.Title))
			}
			if s.Link != "" {
				o.Attributes = append(o.Attributes, text("link", s.Link))
			}
			if s.Service == serviceTheme {
				if s.Theme != nil {
					o.Attributes = append(o.Attributes, text("theme", *s.Theme))
				}
				o.Attributes = append(o.Attributes, otlpAttribute{"at", otlpValue{Int: ptr(strconv.FormatInt(s.At, 10))}})
			}
			if s.Service == servicePillar {
				if s.Pillar != nil {
					o.Attributes = append(o.Attributes, text("pillar", *s.Pillar))
				}
				if s.Position > 0 {
					o.Attributes = append(o.Attributes, number("position", s.Position))
				}
			}
			if s.Findings != nil {
				o.Attributes = append(o.Attributes, number("findings.block", s.Findings.Block), number("findings.soon", s.Findings.Soon))
			}
			if s.Failed {
				o.Status = &otlpStatus{Code: 2, Message: s.Reason}
			}
			out = append(out, o)
		}
		if len(out) > 0 {
			req.ResourceSpans = append(req.ResourceSpans, otlpResource{
				Resource:   otlpAttributes{[]otlpAttribute{text("service.name", service)}},
				ScopeSpans: []otlpScope{{Scope: otlpName{"loom"}, Spans: out}}})
		}
	}
	return req
}
