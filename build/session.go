package build

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// saveType is the name of the Activity that saves a step's session, which Temporal's page shows as the name of its bar.
const saveType = "Save the session"

const (
	// partLimit is how many bytes of text an artifact of a session holds at most.
	partLimit = 1_000_000
	// sessionBudget is how long saving the session of one run may take, tries included.
	sessionBudget = 10 * time.Minute
	// sessionRetry is how long the Activity waits before it tries again, when GitHub gives no delay.
	sessionRetry = 15 * time.Second
	// sessionAnswer is how long GitHub may take for one answer. It is shorter than the Activity's heartbeat allows, or
	// Temporal would take a GitHub that is silent for a lost job.
	sessionAnswer = time.Minute
	// newTokenGrace is how long after the App's token is made that a 401 may still be GitHub not knowing it yet, and
	// newToken is the wait between two tries in that time.
	newTokenGrace = 5 * time.Second
	newToken      = time.Second
)

// Session is what the Activity that saves a session is asked: the step, and its run in GitHub. It holds no session.
type Session struct {
	Step    Step
	Run     int64
	Unended bool `json:",omitempty"` // the run hasn't ended, so there is nothing to read
}

// saveSession has the session of a step's run that has ended saved on the step's issue, and waits until it is saved or
// given up. It changes nothing about how the step ends: what goes wrong is the Activity's warning, or the flow's log.
func saveSession(ctx workflow.Context, s Step, id int64, unended bool) {
	// Also a flow that is cancelled saves the session of the run that it stopped.
	uncancelled, done := workflow.NewDisconnectedContext(ctx)
	defer done()
	options := workflow.ActivityOptions{
		// No limit on all tries together: Temporal would count the time in which no job runs the flow, and a job that takes
		// it up later than that would save nothing.
		StartToCloseTimeout: sessionBudget + 5*time.Minute,
		HeartbeatTimeout:    4 * heartbeat(),
		Summary:             s.title() + ": the session of the run " + fmt.Sprint(id),
		// Only a lost job makes it try again: the Activity gives no error of its own.
		RetryPolicy: &temporal.RetryPolicy{InitialInterval: shorter(15 * time.Second), BackoffCoefficient: 1},
	}
	err := workflow.ExecuteActivity(workflow.WithActivityOptions(uncancelled, options), saveType,
		Session{Step: s, Run: id, Unended: unended}).Get(uncancelled, nil)
	if err != nil {
		workflow.GetLogger(ctx).Warn("The session wasn't saved", "Error", Reason(err))
	}
}

// SaveSession reads the session from the log of the run's job act and saves it as artifacts of the step's issue. It
// fails only when its job is lost, so that it is tried again; what else goes wrong is a warning for the run page.
func (a *Activities) SaveSession(ctx context.Context, s Session) error {
	problem, err := a.saveSession(ctx, s)
	if err != nil {
		return err
	}
	if problem != "" && a.Warn != nil {
		a.Warn(fmt.Sprintf("The session of the step %s for %s isn't saved: %s: %s", s.Step.Name, s.Step.Change, problem, runURL(s.Run)))
	}
	return nil
}

// saveSession says what went wrong, or nothing when the session is saved or there is none.
func (a *Activities) saveSession(ctx context.Context, s Session) (string, error) { //nolint:gocognit // older than the limit
	if s.Unended {
		return "the run hasn't ended", nil
	}
	deadline := a.Clock.now().Add(sessionBudget)
	var log []byte
	var found bool
	err := a.patiently(ctx, deadline, true, nil, func() error {
		var err error
		log, found, err = a.actLog(ctx, s.Run)
		return err
	})
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return "the log can't be read: " + messageOf(err), nil
	}
	if !found {
		return "", nil
	}
	text := sessionOf(string(log))
	if text == "" {
		return "", nil
	}
	parts := cut(text)
	c := s.Step.Change
	// The App's token lasts an hour, so it is made now, after the session is read, and by this try alone.
	artifacts := a.GitHub
	var madeAt *time.Time // when the App's token was made; nil for the job's own
	if c.Repository != "loom" && a.SessionsClientID != "" {
		var token string
		err := a.patiently(ctx, deadline, false, nil, func() error {
			var err error
			token, err = a.signIn(ctx, c.Repository)
			return err
		})
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if err != nil {
			return "the sign-in as the App failed: " + messageOf(err), nil
		}
		artifacts.Token = token
		now := a.Clock.now()
		madeAt = &now
	}
	path := fmt.Sprintf("/repos/tunnel49/%s/issues/%d/artifacts", c.Repository, c.Issue)
	// The issue's artifacts hold the whole text of each, so they are listed only when an earlier try may have saved one.
	mayHave := activity.GetInfo(ctx).Attempt > 1
	have := map[string]bool{}
	for i, part := range parts {
		name := fmt.Sprintf("%s run %d", s.Step.Name, s.Run)
		if len(parts) > 1 {
			name += fmt.Sprintf(" part %d of %d", i+1, len(parts))
		}
		err := a.patiently(ctx, deadline, false, madeAt, func() error {
			if mayHave {
				names, err := a.artifactNames(ctx, artifacts, path)
				if err != nil {
					return err
				}
				have, mayHave = names, false
				activity.RecordHeartbeat(ctx)
			}
			if have[name] {
				return nil
			}
			one, cancel := a.oneAnswer(ctx)
			defer cancel()
			err := artifacts.call(one, "POST", path, map[string]string{"name": name, "type": "generic", "body": part}, nil)
			var answer *badAnswer
			if err != nil && !(errors.As(err, &answer) && (answer.status == 429 || answer.status/100 == 4)) {
				mayHave = true // the artifact may be saved, and only the answer lost
			}
			return err
		})
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if err != nil {
			return messageOf(err), nil
		}
	}
	return "", nil
}

// oneAnswer gives the context of what GitHub is asked at one time.
func (a *Activities) oneAnswer(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, cmp.Or(a.Answer, sessionAnswer))
}

// patiently calls try until it succeeds, fails for good, or the deadline is near. 429, 5xx and no answer are tried again
// after GitHub's delay, and 404 too when missing is true. When made isn't nil, it is when the App's token was made, and a
// 401 is tried again every second until a few seconds after that, since GitHub may not know a new token yet. It gives the
// last error when it gives up.
func (a *Activities) patiently(ctx context.Context, deadline time.Time, missing bool, made *time.Time, try func() error) error {
	for {
		activity.RecordHeartbeat(ctx)
		err := try()
		if err == nil || ctx.Err() != nil {
			return err
		}
		var answer *badAnswer
		delay := sessionRetry
		if errors.As(err, &answer) {
			if answer.status == 401 && made != nil && a.Clock.now().Add(newToken).Before(made.Add(newTokenGrace)) {
				delay = newToken
			} else if answer.status != 429 && answer.status/100 != 5 && !(missing && answer.status == 404) {
				return err
			}
			if answer.retryAfter > 0 && answer.status != 401 {
				delay = answer.retryAfter
			}
		}
		if a.Clock.now().Add(delay).After(deadline) {
			return err
		}
		for left := delay; left > 0; {
			step := min(left, heartbeat())
			if err := a.Clock.sleep(ctx, step); err != nil {
				return err
			}
			activity.RecordHeartbeat(ctx)
			left -= step
		}
	}
}

// actLog gives the log of the run's job act, and false when the job has none: it was skipped, or never got a machine.
func (a *Activities) actLog(ctx context.Context, run int64) ([]byte, bool, error) {
	var jobs struct {
		Jobs []struct {
			ID         int64             `json:"id"`
			Name       string            `json:"name"`
			Conclusion string            `json:"conclusion"`
			Steps      []json.RawMessage `json:"steps"`
		} `json:"jobs"`
	}
	one, cancel := a.oneAnswer(ctx)
	defer cancel()
	if err := a.GitHub.call(one, "GET", a.GitHub.actions()+fmt.Sprintf("runs/%d/jobs?per_page=100", run), nil, &jobs); err != nil {
		return nil, false, err
	}
	for _, j := range jobs.Jobs {
		if j.Name != "act" {
			continue
		}
		if j.Conclusion == "skipped" || len(j.Steps) == 0 {
			return nil, false, nil
		}
		log, err := a.GitHub.send(one, "GET", a.GitHub.actions()+fmt.Sprintf("jobs/%d/logs", j.ID), nil)
		return log, err == nil, err
	}
	return nil, false, nil
}

// signIn signs the job in as the App for one repository, with three calls that begin with a new identity token, and gives
// the App's token. No error has a token in it.
func (a *Activities) signIn(ctx context.Context, repository string) (string, error) {
	id := a.SessionsClientID
	asked := func(method, address, token string, body any, answer any) error {
		activity.RecordHeartbeat(ctx)
		one, cancel := a.oneAnswer(ctx)
		defer cancel()
		var data []byte
		var err error
		if body != nil {
			data, err = json.Marshal(body)
		}
		if err == nil {
			data, err = fetch(one, method, address, token, data)
		}
		var failed *url.Error
		if errors.As(err, &failed) {
			err = failed.Err // the address isn't part of it
		}
		if err != nil {
			return err
		}
		if err := json.Unmarshal(data, answer); err != nil {
			return errors.New("GitHub's answer isn't what it should be")
		}
		return nil
	}
	var identity struct {
		Value string `json:"value"`
	}
	if err := asked("GET", a.IDTokenURL+"&audience=https%3A%2F%2Fgithub.com%2Flogin%2Foauth", a.IDTokenRequest, nil, &identity); err != nil {
		return "", err
	}
	if identity.Value == "" {
		return "", errors.New("GitHub gave no identity token")
	}
	var installation struct {
		ID int64 `json:"id"`
	}
	query := "?client_id=" + url.QueryEscape(id)
	if err := asked("GET", a.GitHub.URL+"/repos/tunnel49/"+repository+"/installation"+query, identity.Value, nil, &installation); err != nil {
		return "", err
	}
	var token struct {
		Token string `json:"token"`
	}
	body := map[string]any{"repositories": []string{repository}, "permissions": map[string]string{"issues": "write"}}
	if err := asked("POST", a.GitHub.URL+fmt.Sprintf("/app/installations/%d/access_tokens", installation.ID)+query, identity.Value, body, &token); err != nil {
		return "", err
	}
	if token.Token == "" {
		return "", errors.New("GitHub gave no token")
	}
	return token.Token, nil
}

// artifactNames gives the names of all artifacts of an issue, from the pages of its list.
func (a *Activities) artifactNames(ctx context.Context, g GitHub, path string) (map[string]bool, error) {
	names := map[string]bool{}
	one, cancel := a.oneAnswer(ctx)
	defer cancel()
	for page := 1; ; page++ {
		var list []struct {
			Name string `json:"name"`
		}
		if err := g.call(one, "GET", fmt.Sprintf("%s?per_page=100&page=%d", path, page), nil, &list); err != nil {
			return nil, err
		}
		for _, e := range list {
			names[e.Name] = true
		}
		if len(list) < 100 {
			return names, nil
		}
	}
}

// sessionOf gives the lines of the session that a log has, in its order and without their times, with a line break
// between them. They are never parsed: GitHub masks what looks like a credential, so a few aren't valid JSON.
func sessionOf(log string) string {
	var lines []string
	for _, line := range strings.Split(strings.TrimPrefix(log, "\ufeff"), "\n") {
		line = strings.TrimSuffix(line, "\r")
		_, text, ok := strings.Cut(line, " ")
		if !ok {
			continue
		}
		if strings.HasPrefix(text, `{"type":`) || strings.HasPrefix(text, "{") && strings.Contains(text, `"type":"result"`) {
			lines = append(lines, text)
		}
	}
	return strings.ToValidUTF8(strings.Join(lines, "\n"), "\ufffd")
}

// cut gives the parts of a text, each of at most partLimit bytes and of whole characters. The same text always gives the
// same parts.
func cut(text string) []string {
	var parts []string
	for len(text) > partLimit {
		at := partLimit
		for at > 0 && !utf8.RuneStart(text[at]) {
			at--
		}
		parts = append(parts, text[:at])
		text = text[at:]
	}
	return append(parts, text)
}

// messageOf gives GitHub's own message of an answer, or the error's.
func messageOf(err error) string {
	var answer *badAnswer
	if !errors.As(err, &answer) {
		return err.Error()
	}
	var body struct {
		Message string `json:"message"`
	}
	text := strings.TrimSpace(answer.message)
	if json.Unmarshal([]byte(text), &body) == nil && body.Message != "" {
		text = body.Message
	}
	if len(text) > 500 {
		text = strings.ToValidUTF8(text[:500], "") + "…"
	}
	return fmt.Sprintf("GitHub answered %d: %s", answer.status, text)
}
