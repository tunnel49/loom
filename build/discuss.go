package build

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// discussing is the name of the flow that runs one round of a discussion. It holds no lock and has a Task Queue of its own
// for each issue.
const discussing = "discuss"

// discussLimit is how long the step discuss may take.
const discussLimit = 2 * time.Hour

// discussRepository is the only repository whose issues the flow answers on.
const discussRepository = "loom"

// The Activities of a round, by the names that Temporal's page shows.
const (
	discussionType = "Read the discussion"
	eyesType       = "Set 👀 on the comment"
	answerType     = "Read the step's answer"
	writeType      = "Write the answer on the issue"
	failedType     = "Say on the issue that the round failed"
)

// Due is what a round finds on its issue: the newest comment that makes it due, or why none does.
type Due struct {
	Why     string // set when no round is due
	Comment int64  // the ID of the newest comment that nobody has answered
	// Task: the comment answers a reason for no design, and a design is due, so the flow task starts instead of a round.
	Task    bool   `json:",omitempty"`
	AskedBy string `json:",omitempty"` // who wrote the comment, when Task is set
}

// Reply is the reply to one thing that somebody asked, in the step's answer.
type Reply struct {
	Asked string `json:"asked"`
	Reply string `json:"reply"`
}

// Question is something that a person has to tell or decide, with the option that the agent suggests.
type Question struct {
	Question   string `json:"question"`
	Suggestion string `json:"suggestion"`
}

// Handed is what the step's run hands on (answer.json of its artifact answer).
type Handed struct {
	Replies    []Reply    `json:"replies"`
	Understood []string   `json:"understood"`
	Questions  []Question `json:"questions"`
	Open       []string   `json:"open"`
	Needed     bool       `json:"needed"`
	ReadTo     string     `json:"read_to"`
}

func (h Handed) needed() bool {
	return h.Needed && len(h.Replies)+len(h.Understood)+len(h.Questions)+len(h.Open) > 0
}

// DiscussIssue runs one round of the discussion on a Task in loom: when a person has written something that no answer
// covers, it runs the step discuss and writes what that hands back as a comment on the issue. It holds no lock. It never
// waits for a person, or for Claude's limit. When it fails or is cancelled, the issue gets a comment that says so.
func DiscussIssue(ctx workflow.Context, c Change) (Built, error) {
	return traced(discussIssue, discussing)(ctx, c)
}

func discussIssue(ctx workflow.Context, c Change) (Built, error) {
	if c.Repository != discussRepository {
		return Built{}, temporal.NewNonRetryableApplicationError(fmt.Sprintf(
			"the flow discuss answers on loom's own issues only, and %s isn't one", c), "NotLoom", nil)
	}
	var tried attempt
	built, err := round(ctx, c, &tried)
	if err == nil {
		return built, nil
	}
	// The comment is the flow's to write also when the flow is cancelled.
	uncancelled, done := workflow.NewDisconnectedContext(ctx)
	defer done()
	saying := labelled(every(uncancelled, 10*time.Second, 2*time.Minute), "Say on "+c.String()+" that the round failed")
	var answer string
	if sayErr := workflow.ExecuteActivity(saying, failedType, c, tried).Get(uncancelled, &answer); sayErr != nil {
		text := "the comment that says so can't be written: " + Reason(sayErr)
		if temporal.IsCanceledError(err) {
			return Built{}, temporal.NewCanceledError(text)
		}
		return Built{}, temporal.NewNonRetryableApplicationError(Reason(err)+"; "+text, "NoFailureComment", nil)
	}
	if answer != "" {
		return Built{Run: tried.Run, Comment: answer}, nil
	}
	return built, err
}

// attempt is the answer that a round has tried to write, and the step's run that gave it. It is empty before that.
type attempt struct {
	Handed Handed
	Run    string
}

// round does what discussIssue is for, without saying on the issue that it failed. It sets tried before it writes
// the answer, which can be on the issue also when the writing fails.
func round(ctx workflow.Context, c Change, tried *attempt) (Built, error) {
	fail := func(err error, text, kind string) (Built, error) {
		if ctx.Err() != nil || temporal.IsCanceledError(err) {
			return Built{}, err
		}
		return Built{}, temporal.NewNonRetryableApplicationError(text+Reason(err), kind, nil)
	}
	var due Due
	reading := labelled(every(ctx, 15*time.Second, 2*time.Minute), "Read the discussion on "+c.String())
	if err := workflow.ExecuteActivity(reading, discussionType, c).Get(ctx, &due); err != nil {
		return fail(err, "the discussion can't be read: ", "DiscussionUnread")
	}
	if due.Why != "" {
		return Built{Nothing: due.Why}, nil
	}
	eyes := labelled(every(ctx, 15*time.Second, 2*time.Minute), "Set 👀 on the newest comment of "+c.String())
	if err := workflow.ExecuteActivity(eyes, eyesType, c, due.Comment).Get(ctx, nil); err != nil {
		return fail(err, "👀 can't be set on the comment: ", "NoEyes")
	}
	if due.Task {
		var id int64
		once := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
			StartToCloseTimeout: 30 * time.Second,
			RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 1},
		})
		if err := workflow.ExecuteActivity(labelled(once, "Start the flow task for "+c.String()), startTaskType, c, due.AskedBy).Get(ctx, &id); err != nil {
			return fail(err, "the design can't be started: ", "NoDesignStart")
		}
		return Built{Started: runURL(id)}, nil
	}
	step, err := runStep(ctx, Step{Name: discussing, Change: c}, discussLimit, "")
	if err != nil {
		return fail(err, "no answer was written: ", "NoAnswer")
	}
	var handed Handed
	handing := labelled(every(ctx, 15*time.Second, 2*time.Minute), "Read what the step handed back")
	if err := workflow.ExecuteActivity(handing, answerType, c, step.ID).Get(ctx, &handed); err != nil {
		return fail(err, "no answer was written, since what the step handed back can't be read ("+step.URL+"): ", "AnswerUnread")
	}
	trackerOf(ctx).flush(ctx)
	if !handed.needed() {
		return Built{Run: step.URL, Quiet: true}, nil
	}
	*tried = attempt{Handed: handed, Run: step.URL}
	// The answer is there, so it is written also when the flow is cancelled meanwhile: a write can't be taken back.
	uncancelled, done := workflow.NewDisconnectedContext(ctx)
	defer done()
	var comment string
	writing := labelled(every(uncancelled, 10*time.Second, 2*time.Minute), "Write the answer on "+c.String())
	if err := workflow.ExecuteActivity(writing, writeType, c, handed, step.URL).Get(uncancelled, &comment); err != nil {
		return fail(err, "the answer can't be written ("+step.URL+"): ", "NoAnswerComment")
	}
	return Built{Run: step.URL, Comment: comment}, nil
}

// comment is a comment of an issue as GraphQL gives it.
type comment struct {
	Body         string
	URL          string `json:"url"`
	CreatedAt    string
	Author       gqlUser
	LastEditedAt string
	Editor       gqlUser
}

type gqlUser struct {
	Typename string `json:"__typename"` // Bot for an App's user
	Login    string
}

// rest gives the user's login as REST knows it: GraphQL leaves the [bot] out of an App's.
func (u gqlUser) rest() string {
	if u.Typename == "Bot" {
		return u.Login + "[bot]"
	}
	return u.Login
}

// writer gives the last one to write the comment. Times are RFC 3339 in UTC, so they sort as text.
func (m comment) writer() gqlUser {
	if m.LastEditedAt > m.CreatedAt {
		return m.Editor
	}
	return m.Author
}

// An answer begins with this mark, and counts as the factory's only when github-actions[bot] was the last to write it.
const answerMark = "<!-- loom:answer"

var (
	commentNumber = regexp.MustCompile(`#issuecomment-(\d+)$`)
	readToMark    = regexp.MustCompile(`^<!-- loom:answer read-to: (\S+) -->`)
)

// commentID gives the number that ends a comment's address, which is its ID in the REST API and grows with time.
func commentID(address string) (int64, bool) {
	m := commentNumber.FindStringSubmatch(address)
	if m == nil {
		return 0, false
	}
	id, err := strconv.ParseInt(m[1], 10, 64)
	return id, err == nil
}

// isNoDesign says whether the comment is the factory's reason for writing no design, on the same terms as an answer.
func (m comment) isNoDesign() bool {
	return m.writer().rest() == "github-actions[bot]" && strings.HasPrefix(m.Body, noDesignMark)
}

func (m comment) isAnswer() bool {
	return m.writer().rest() == "github-actions[bot]" && strings.HasPrefix(m.Body, answerMark)
}

const commentsQuery = `query($owner: String!, $name: String!, $number: Int!, $first: Int!, $after: String) {
  repository(owner: $owner, name: $name) {
    issue(number: $number) {
      comments(first: $first, after: $after) {
        nodes { body url createdAt author { __typename login } lastEditedAt editor { __typename login } }
        pageInfo { hasNextPage endCursor }
      }
    }
  }
}`

// comments gives all comments on the issue, the oldest first.
func (a *Activities) comments(ctx context.Context, c Change) ([]comment, error) {
	var all []comment
	var after any
	for {
		var answer struct {
			Data struct {
				Repository struct {
					Issue *struct {
						Comments struct {
							Nodes    []comment
							PageInfo struct {
								HasNextPage bool
								EndCursor   string
							}
						}
					}
				}
			}
			Errors []struct{ Message string }
		}
		vars := map[string]any{"owner": "tunnel49", "name": c.Repository, "number": c.Issue, "first": 100, "after": after}
		if err := a.GitHub.call(ctx, "POST", "/graphql", map[string]any{"query": commentsQuery, "variables": vars}, &answer); err != nil {
			return nil, err
		}
		if len(answer.Errors) > 0 {
			return nil, fmt.Errorf("GitHub answered: %s", answer.Errors[0].Message)
		}
		if answer.Data.Repository.Issue == nil {
			return nil, errors.New("GitHub has no such issue")
		}
		page := answer.Data.Repository.Issue.Comments
		all = append(all, page.Nodes...)
		if !page.PageInfo.HasNextPage {
			return all, nil
		}
		after = page.PageInfo.EndCursor
	}
}

// writes tells whether role is Write or more. It is a copy of the one in internal/prepare/issue.go.
func writes(role string) bool { return role == "write" || role == "maintain" || role == "admin" }

// FindDiscussion finds out whether a round is due on a Task: it is when someone with Write in loom was the last to write a
// comment that no answer covers. It gives the newest such comment, or why there is none.
func (a *Activities) FindDiscussion(ctx context.Context, c Change) (Due, error) { //nolint:gocognit // older than the limit
	var issue struct {
		State       string    `json:"state"`
		PullRequest *struct{} `json:"pull_request"`
		Type        *struct {
			Name string `json:"name"`
		} `json:"type"`
		Labels []struct {
			Name string `json:"name"`
		} `json:"labels"`
	}
	repo := "/repos/tunnel49/" + c.Repository
	if err := a.GitHub.call(ctx, "GET", fmt.Sprintf("%s/issues/%d", repo, c.Issue), nil, &issue); err != nil {
		return Due{}, err
	}
	switch {
	case issue.State != "open":
		return Due{Why: "the issue is closed"}, nil
	case !slices.ContainsFunc(issue.Labels, func(l struct {
		Name string `json:"name"`
	}) bool {
		return l.Name == "loom:active"
	}):
		return Due{Why: "the Task isn't active: it lacks the label loom:active"}, nil
	case issue.PullRequest != nil || issue.Type == nil || issue.Type.Name != "Task":
		return Due{Why: "the flow works on Tasks only"}, nil
	}
	all, err := a.comments(ctx, c)
	if err != nil {
		return Due{}, err
	}
	var covered int64  // the newest answer covers the comments up to the one it names
	var noDesign int64 // the reason for no design, when it is newer than the newest answer
	for _, m := range all {
		switch {
		case m.isAnswer():
			covered, noDesign = 0, 0
			if named := readToMark.FindStringSubmatch(m.Body); named != nil {
				covered, _ = commentID(named[1])
			}
		case m.isNoDesign():
			noDesign, _ = commentID(m.URL)
		}
	}
	var newest int64
	var newestBy string
	roles := map[string]bool{} // whether each writer has Write
	for _, m := range all {
		id, ok := commentID(m.URL)
		if !ok || id <= covered || m.isAnswer() {
			continue
		}
		w := m.writer()
		if w.Login == "" || w.Typename == "Bot" { // a user that GitHub no longer knows, or an App
			continue
		}
		can, known := roles[w.Login]
		if !known {
			var answer struct {
				RoleName string `json:"role_name"`
			}
			path := repo + "/collaborators/" + url.PathEscape(w.Login) + "/permission"
			if err := a.GitHub.call(ctx, "GET", path, nil, &answer); err != nil {
				return Due{}, fmt.Errorf("the role of %s can't be read: %w", w.Login, err)
			}
			can = writes(answer.RoleName)
			roles[w.Login] = can
		}
		if can && id > newest {
			newest, newestBy = id, w.Login
		}
	}
	if newest == 0 {
		return Due{Why: "everything on the issue is answered"}, nil
	}
	if noDesign != 0 && newest > noDesign {
		// An answer to the reason for no design starts the design again, when a design is what the Task is due.
		phase, err := a.FindPhase(ctx, c)
		var app *temporal.ApplicationError
		switch {
		case errors.As(err, &app) && app.NonRetryable():
			// The Task names no change, so no design is due.
		case err != nil:
			return Due{}, err
		case phase.Due == phasePropose:
			return Due{Comment: newest, Task: true, AskedBy: newestBy}, nil
		}
	}
	return Due{Comment: newest}, nil
}

// refusedBy gives the error that Temporal doesn't try again when GitHub has refused, and err itself when another try can go
// better.
func refusedBy(err error) error {
	var answer *badAnswer
	if errors.As(err, &answer) && answer.status/100 == 4 {
		return temporal.NewNonRetryableApplicationError(err.Error(), refused, nil)
	}
	return err
}

// SetEyes sets 👀 on a comment. GitHub sets it once, however often it is asked.
func (a *Activities) SetEyes(ctx context.Context, c Change, id int64) error {
	path := fmt.Sprintf("/repos/tunnel49/%s/issues/comments/%d/reactions", c.Repository, id)
	return refusedBy(a.GitHub.call(ctx, "POST", path, map[string]string{"content": "eyes"}, nil))
}

// StepAnswer reads what the run of the step discuss handed on.
func (a *Activities) StepAnswer(ctx context.Context, c Change, id int64) (Handed, error) {
	data, err := a.GitHub.artifact(ctx, id, "answer", "answer.json")
	if err != nil {
		return Handed{}, err
	}
	var h Handed
	if err := json.Unmarshal(data, &h); err != nil {
		return Handed{}, temporal.NewNonRetryableApplicationError("answer.json isn't in the right form: "+err.Error(), "BadAnswer", nil)
	}
	if !h.needed() {
		return h, nil
	}
	base := fmt.Sprintf("https://github.com/tunnel49/%s/issues/%d#issuecomment-", c.Repository, c.Issue)
	if rest, ok := strings.CutPrefix(h.ReadTo, base); !ok || !digits.MatchString(rest) {
		return Handed{}, temporal.NewNonRetryableApplicationError("answer.json names no comment of the issue that it was read to", "BadAnswer", nil)
	}
	return h, nil
}

// post writes a comment on the issue and gives its address. A write that fails may have been made all the same, so a
// later try looks for the comment first.
func (a *Activities) post(ctx context.Context, c Change, body string) (string, error) {
	if activity.GetInfo(ctx).Attempt > 1 {
		if there, err := a.find(ctx, c, body); err != nil || there != "" {
			return there, err
		}
	}
	var made struct {
		URL string `json:"html_url"`
	}
	if err := a.GitHub.call(ctx, "POST", fmt.Sprintf("/repos/tunnel49/%s/issues/%d/comments", c.Repository, c.Issue),
		map[string]string{"body": body}, &made); err != nil {
		return "", refusedBy(err)
	}
	return made.URL, nil
}

// find gives the address of the factory's comment on the issue that has this text, or nothing when there is none.
func (a *Activities) find(ctx context.Context, c Change, body string) (string, error) {
	all, err := a.comments(ctx, c)
	if err != nil {
		return "", refusedBy(err)
	}
	for _, m := range all {
		if m.writer().rest() == "github-actions[bot]" && strings.TrimSpace(m.Body) == strings.TrimSpace(body) {
			return m.URL, nil
		}
	}
	return "", nil
}

// WriteAnswer writes the step's answer as a comment on the issue and gives its address.
func (a *Activities) WriteAnswer(ctx context.Context, c Change, h Handed, run string) (string, error) {
	return a.post(ctx, c, answerBody(h, run))
}

// SayFailed writes the comment that says that the round failed. When the round has tried to write its answer and that is on
// the issue after all, it writes nothing and gives the answer's address.
func (a *Activities) SayFailed(ctx context.Context, c Change, tried attempt) (string, error) {
	if tried.Run != "" {
		if there, err := a.find(ctx, c, answerBody(tried.Handed, tried.Run)); err != nil || there != "" {
			return there, err
		}
	}
	_, err := a.post(ctx, c, failedBody(a.Job))
	return "", err
}

// failedBody is the comment of a round that failed. It holds no reason, which may hold words of the agent's, and doesn't
// begin with the mark of an answer.
func failedBody(job string) string {
	the := "the run"
	if job != "" {
		the = "[the run](" + job + ")"
	}
	return "The factory couldn't answer this time: " + the + " says why. Another comment starts a new try."
}

var (
	issueReference = regexp.MustCompile(`#(\d)`)
	ghReference    = regexp.MustCompile(`(?i)(gh-)(\d)`)
	pathReference  = regexp.MustCompile(`/(\d)`) // GitHub links tunnel49/loom/issues/1 without an address before it
	webAddress     = regexp.MustCompile(`(?i)(www)\.`)
	lineStart      = regexp.MustCompile(`(?m)^[ \t]*(\d*)([-+=:.)]?)`)
	lineBreaks     = regexp.MustCompile(`\s*\n\s*`)
	digits         = regexp.MustCompile(`^\d+$`)
)

// zeroWidth is a zero-width space, which breaks what GitHub would link or notify. In the comment it is zeroWidthEntity: the
// character itself can get lost on its way into GitHub's text, and the links would be back.
const (
	zeroWidth       = "\u200b"
	zeroWidthEntity = "&#8203;"
)

// harmless makes text that an agent wrote one that notifies nobody, links and closes no issue, links no address, shows no image and is no markup, and
// that still reads as it was written, also on a phone. A line loses its indentation, which would make it code. In www. the
// zero-width space stands before the dot: after it, GitHub would still link the address. Characters that
// nobody sees are left out: they could hide one of these from this function, and get lost later. A dollar sign begins a formula even
// after a backslash, so it gets the tags that GitHub's documentation gives for it.
func harmless(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, s)
	s = strings.NewReplacer("\r\n", "\n", "\r", "\n", "@", "@"+zeroWidth, "://", ":"+zeroWidth+"//").Replace(s)
	s = issueReference.ReplaceAllString(s, "#"+zeroWidth+"$1")
	s = ghReference.ReplaceAllString(s, "${1}"+zeroWidth+"$2")
	s = pathReference.ReplaceAllString(s, "/"+zeroWidth+"$1")
	s = webAddress.ReplaceAllString(s, "${1}"+zeroWidth+".")
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune("\\`*_[]<>&!|~#", r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	s = lineStart.ReplaceAllStringFunc(b.String(), func(start string) string {
		parts := lineStart.FindStringSubmatch(start)
		if parts[2] == "" {
			return parts[1]
		}
		return parts[1] + `\` + parts[2] // a list, a heading's underline or a table
	})
	return strings.NewReplacer("$", "<span>$</span>", zeroWidth, zeroWidthEntity).Replace(s)
}

// oneLine is harmless for text that stands in one line, or in one item of a list.
func oneLine(s string) string {
	return lineBreaks.ReplaceAllString(harmless(strings.TrimSpace(s)), " ")
}

// answerBody is the comment that shows the step's answer, in the order of its parts. A part that is empty is left out.
func answerBody(h Handed, run string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s read-to: %s -->\n**The factory's agent answers.** ([run](%s))\n", answerMark, h.ReadTo, run)
	for _, r := range h.Replies {
		fmt.Fprintf(&b, "\n**%s**\n%s\n", oneLine(r.Asked), harmless(strings.TrimSpace(r.Reply)))
	}
	if len(h.Understood) > 0 {
		b.WriteString("\n**What I understood**\n")
		for _, u := range h.Understood {
			fmt.Fprintf(&b, "- %s\n", oneLine(u))
		}
	}
	if len(h.Questions) > 0 {
		b.WriteString("\n**What I need to know**\n")
		for i, q := range h.Questions {
			fmt.Fprintf(&b, "%d. %s\n   I suggest: %s\n", i+1, oneLine(q.Question), oneLine(q.Suggestion))
		}
	}
	if len(h.Open) > 0 {
		b.WriteString("\n**Still open**\n")
		for _, o := range h.Open {
			fmt.Fprintf(&b, "- %s\n", oneLine(o))
		}
	}
	return b.String()
}
