package build

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// splitting is the name of the flow that splits one of loom's Stories into Tasks.
const splitting = "split"

// splitLimit is how long the step split may take.
const splitLimit = 2 * time.Hour

// The Activities of the flow, by the names that Temporal's page shows.
const (
	storyType        = "Read the Story"
	tasksType        = "Read what the step handed back"
	knownType        = "Read the Story's sub-issues"
	fileType         = "File the Task"
	subLinkType      = "Make the Task a sub-issue of the Story"
	blockType        = "Set what blocks the Task"
	splitCommentType = "Write the comment on the Story"
)

// SplitTask is a Task as the step hands it back (tasks.json of its artifact tasks).
type SplitTask struct {
	Title    string   `json:"title"`
	Gives    string   `json:"gives"`
	Assumes  []string `json:"assumes"`
	MustHold []string `json:"must_hold"`
	DoneWhen []string `json:"done_when"`
	Change   string   `json:"change"`
	After    []string `json:"after"`
}

// Unclear is something that the Story leaves open, with what the agent suggests.
type Unclear struct {
	Question   string `json:"question"`
	Suggestion string `json:"suggestion"`
}

// Split is what the step hands on: the Tasks, with what has to be done first at the top, and what is unclear.
type Split struct {
	Cases      []string    `json:"cases"`
	TurnedDown string      `json:"turned_down"`
	Tasks      []SplitTask `json:"tasks"`
	Unclear    []Unclear   `json:"unclear"`
}

// Story is what the flow finds of the issue it was started for: why the issue is no Story that it splits.
type Story struct {
	Why string
}

// Known is a sub-issue of the Story: where it is, and the change that its text names, empty when it names none.
type Known struct {
	Repository string // with its owner
	Number     int
	ID         int64 // which GitHub knows it by, when it links issues
	Change     string
}

func (k Known) text(here string) string {
	if k.Repository == here {
		return fmt.Sprintf("#%d", k.Number)
	}
	return fmt.Sprintf("%s#%d", k.Repository, k.Number)
}

// Filed is an issue that the flow made.
type Filed struct {
	Number int
	ID     int64
	URL    string
}

// SplitStory runs the step split on a Story of loom's and files the Tasks that it hands back, each a sub-issue of the Story and
// blocked by what comes before it. Then it writes one comment on the Story, with links to the Tasks and what is unclear. It
// starts no step for any other issue. It never changes the Story, and doesn't wait for Claude's limit.
func SplitStory(ctx workflow.Context, c Change) (Built, error) {
	return traced(splitStory, splitting)(ctx, c)
}

func splitStory(ctx workflow.Context, c Change) (Built, error) { //nolint:gocognit // older than the limit
	if c.Repository != discussRepository {
		return Built{}, temporal.NewNonRetryableApplicationError(fmt.Sprintf(
			"the flow split works on loom's own Stories only, and %s isn't one", c), "NotLoom", nil)
	}
	fail := func(err error, text, kind string) (Built, error) {
		if ctx.Err() != nil || temporal.IsCanceledError(err) {
			return Built{}, err
		}
		return Built{}, temporal.NewNonRetryableApplicationError(text+Reason(err), kind, nil)
	}
	var story Story
	reading := labelled(every(ctx, 15*time.Second, 2*time.Minute), "Read "+c.String())
	if err := workflow.ExecuteActivity(reading, storyType, c).Get(ctx, &story); err != nil {
		return fail(err, "the Story can't be read: ", "StoryUnread")
	}
	if story.Why != "" {
		return Built{Nothing: story.Why}, nil
	}
	step, err := runStep(ctx, Step{Name: splitting, Change: c}, splitLimit, "")
	if err != nil {
		return fail(err, "no Task was filed: ", "NoTasks")
	}
	var split Split
	handing := labelled(every(ctx, 15*time.Second, 2*time.Minute), "Read what the step handed back")
	if err := workflow.ExecuteActivity(handing, tasksType, step.ID).Get(ctx, &split); err != nil {
		return fail(err, "no Task was filed, since what the step handed back can't be read ("+step.URL+"): ", "TasksUnread")
	}
	trackerOf(ctx).flush(ctx)
	if strings.TrimSpace(split.TurnedDown) != "" {
		uncancelled, done := workflow.NewDisconnectedContext(ctx)
		defer done()
		var comment string
		writing := labelled(every(uncancelled, 10*time.Second, 2*time.Minute), "Write the comment on "+c.String())
		if err := workflow.ExecuteActivity(writing, splitCommentType, c, turnedDownBody(split.TurnedDown, step.URL)).Get(uncancelled, &comment); err != nil {
			return Built{}, temporal.NewNonRetryableApplicationError(fmt.Sprintf(
				"the Story is turned down, but the comment on it can't be written (%s): %s", step.URL, Reason(err)), "NoSplitComment", nil)
		}
		return Built{Run: step.URL, Comment: comment, TurnedDown: true}, nil
	}
	if len(split.Tasks)+len(split.Unclear) == 0 {
		return Built{Run: step.URL, NothingToFile: true}, nil
	}
	// What each Task comes after is known before anything is filed: it is an earlier Task of the list or a sub-issue.
	var known []Known
	for _, t := range split.Tasks {
		if len(t.After) > 0 {
			reading := labelled(every(ctx, 15*time.Second, 2*time.Minute), "Read the sub-issues of "+c.String())
			if err := workflow.ExecuteActivity(reading, knownType, c).Get(ctx, &known); err != nil {
				return fail(err, "no Task was filed, since the sub-issues of the Story can't be read ("+step.URL+"): ", "SubIssuesUnread")
			}
			break
		}
	}
	blockers := make([][]Known, len(split.Tasks)) // by Task: what it comes after, apart from the earlier Tasks
	for i, t := range split.Tasks {
		for _, after := range t.After {
			if slices.ContainsFunc(split.Tasks[:i], func(e SplitTask) bool { return e.Change == after }) {
				continue
			}
			at := slices.IndexFunc(known, func(k Known) bool { return k.Change == after })
			if at < 0 {
				return Built{}, temporal.NewNonRetryableApplicationError(fmt.Sprintf(
					"no Task was filed: Task %d, %q, comes after the change %s, which neither the step's list nor a sub-issue of the Story names (%s)",
					i+1, t.Title, after, step.URL), "UnknownChange", nil)
			}
			blockers[i] = append(blockers[i], known[at])
		}
	}

	// What is filed stays, so it is done also when the flow is cancelled meanwhile.
	uncancelled, done := workflow.NewDisconnectedContext(ctx)
	defer done()
	once := workflow.WithActivityOptions(uncancelled, workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute, RetryPolicy: &temporal.RetryPolicy{MaximumAttempts: 1}})
	var filed []Filed
	links := func() string {
		var s string
		for _, f := range filed {
			s += " " + f.URL
		}
		if s == "" {
			return ""
		}
		return "; the Tasks filed before that:" + s
	}
	stopped := func(err error, what string, i int) (Built, error) {
		return Built{}, temporal.NewNonRetryableApplicationError(fmt.Sprintf(
			"no further Task was filed and no comment written: GitHub refused %s of Task %d: %s%s (%s)",
			what, i+1, Reason(err), links(), step.URL), "NoTask", nil)
	}
	for i, t := range split.Tasks {
		var before []string
		for _, after := range t.After {
			if at := slices.IndexFunc(split.Tasks[:i], func(e SplitTask) bool { return e.Change == after }); at >= 0 {
				before = append(before, fmt.Sprintf("#%d", filed[at].Number))
			}
		}
		for _, k := range blockers[i] {
			before = append(before, k.text("tunnel49/"+discussRepository))
		}
		var made Filed
		err := workflow.ExecuteActivity(labelled(once, "File Task "+fmt.Sprint(i+1)), fileType, c, taskBody(t, c.Issue, before, step.URL), t.Title).Get(uncancelled, &made)
		if err != nil {
			return stopped(err, "the issue", i)
		}
		filed = append(filed, made)
		if err := workflow.ExecuteActivity(labelled(once, fmt.Sprintf("Make #%d a sub-issue of #%d", made.Number, c.Issue)), subLinkType, c, made.ID).Get(uncancelled, nil); err != nil {
			return stopped(err, "making it a sub-issue", i)
		}
		var ids []int64
		for _, after := range t.After {
			if at := slices.IndexFunc(split.Tasks[:i], func(e SplitTask) bool { return e.Change == after }); at >= 0 {
				ids = append(ids, filed[at].ID)
			}
		}
		for _, k := range blockers[i] {
			ids = append(ids, k.ID)
		}
		for _, id := range ids {
			if err := workflow.ExecuteActivity(labelled(once, fmt.Sprintf("Block #%d", made.Number)), blockType, c, made.Number, id).Get(uncancelled, nil); err != nil {
				return stopped(err, "what blocks it", i)
			}
		}
	}
	built := Built{Run: step.URL}
	for _, f := range filed {
		built.Tasks = append(built.Tasks, f.URL)
	}
	var numbers []int
	for _, f := range filed {
		numbers = append(numbers, f.Number)
	}
	var comment string
	writing := labelled(every(uncancelled, 10*time.Second, 2*time.Minute), "Write the comment on "+c.String())
	if err := workflow.ExecuteActivity(writing, splitCommentType, c, splitBody(split.Cases, numbers, split.Unclear, step.URL)).Get(uncancelled, &comment); err != nil {
		return Built{}, temporal.NewNonRetryableApplicationError(fmt.Sprintf(
			"the Tasks are filed, but the comment on the Story can't be written (%s): %s%s", step.URL, Reason(err), links()), "NoSplitComment", nil)
	}
	built.Comment = comment
	return built, nil
}

// FindStory finds out whether the issue is an open Story of loom's that is active, and gives why not when it isn't.
func (a *Activities) FindStory(ctx context.Context, c Change) (Story, error) {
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
	if err := a.GitHub.call(ctx, "GET", fmt.Sprintf("/repos/tunnel49/%s/issues/%d", c.Repository, c.Issue), nil, &issue); err != nil {
		return Story{}, err
	}
	switch {
	case issue.State != "open":
		return Story{Why: "the issue is closed"}, nil
	case !slices.ContainsFunc(issue.Labels, func(l struct {
		Name string `json:"name"`
	}) bool {
		return l.Name == "loom:active"
	}):
		return Story{Why: "the Story isn't active: it lacks the label loom:active"}, nil
	case issue.PullRequest != nil || issue.Type == nil || issue.Type.Name != "Story":
		return Story{Why: "the flow works on Stories only"}, nil
	}
	return Story{}, nil
}

// StepTasks reads what the run of the step split handed on.
func (a *Activities) StepTasks(ctx context.Context, id int64) (Split, error) {
	data, err := a.GitHub.artifact(ctx, id, "tasks", "tasks.json")
	if err != nil {
		return Split{}, err
	}
	bad := func(why string) (Split, error) {
		return Split{}, temporal.NewNonRetryableApplicationError("tasks.json isn't in the right form: "+why, "BadTasks", nil)
	}
	var s Split
	var parts struct {
		Cases      *[]string `json:"cases"`
		TurnedDown *string   `json:"turned_down"`
	}
	if err := json.Unmarshal(data, &parts); err != nil {
		return bad(err.Error())
	}
	if parts.Cases == nil || parts.TurnedDown == nil {
		return bad("it lacks cases or turned_down")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return bad(err.Error())
	}
	if _, err := dec.Token(); err != io.EOF {
		return bad("something follows it")
	}
	for i, t := range s.Tasks {
		if strings.TrimSpace(t.Title) == "" || !changeName.MatchString(t.Change) || t.Change == "archive" {
			return bad(fmt.Sprintf("Task %d has no title, or a change that is no change's name", i+1))
		}
		if t.Assumes == nil || slices.ContainsFunc(t.Assumes, func(a string) bool { return strings.TrimSpace(a) == "" }) {
			return bad(fmt.Sprintf("Task %d lacks assumes, or has an empty text in it", i+1))
		}
		for _, after := range t.After {
			if !changeName.MatchString(after) {
				return bad(fmt.Sprintf("Task %d comes after %q, which is no change's name", i+1, after))
			}
		}
	}
	return s, nil
}

// StorySubIssues gives the sub-issues of the Story, open and closed, with the change that each names.
func (a *Activities) StorySubIssues(ctx context.Context, c Change) ([]Known, error) {
	var all []Known
	for page := 1; ; page++ {
		var subs []struct {
			ID            int64  `json:"id"`
			Number        int    `json:"number"`
			Body          string `json:"body"`
			RepositoryURL string `json:"repository_url"`
		}
		path := fmt.Sprintf("/repos/tunnel49/%s/issues/%d/sub_issues?per_page=100&page=%d", c.Repository, c.Issue, page)
		if err := a.GitHub.call(ctx, "GET", path, nil, &subs); err != nil {
			return nil, err
		}
		for _, s := range subs {
			parts := strings.Split(s.RepositoryURL, "/")
			repository := "tunnel49/" + c.Repository
			if n := len(parts); n >= 2 {
				repository = parts[n-2] + "/" + parts[n-1]
			}
			change, _ := changeNamed(s.Body)
			all = append(all, Known{Repository: repository, Number: s.Number, ID: s.ID, Change: change})
		}
		if len(subs) < 100 {
			return all, nil
		}
	}
}

// FileTask makes the issue of a Task in loom, of the type Task and without a label, and gives it. It is tried once: a write that
// failed may have been made all the same.
func (a *Activities) FileTask(ctx context.Context, c Change, body, title string) (Filed, error) {
	var made struct {
		ID     int64  `json:"id"`
		Number int    `json:"number"`
		URL    string `json:"html_url"`
	}
	err := a.GitHub.call(ctx, "POST", "/repos/tunnel49/"+c.Repository+"/issues",
		map[string]string{"title": title, "body": body, "type": "Task"}, &made)
	return Filed{Number: made.Number, ID: made.ID, URL: made.URL}, refusedBy(err)
}

// LinkSubIssue makes the issue with GitHub's ID a sub-issue of the Story.
func (a *Activities) LinkSubIssue(ctx context.Context, c Change, id int64) error {
	path := fmt.Sprintf("/repos/tunnel49/%s/issues/%d/sub_issues", c.Repository, c.Issue)
	return refusedBy(a.GitHub.call(ctx, "POST", path, map[string]int64{"sub_issue_id": id}, nil))
}

// BlockTask makes the issue with GitHub's ID block the Task of that number.
func (a *Activities) BlockTask(ctx context.Context, c Change, number int, id int64) error {
	path := fmt.Sprintf("/repos/tunnel49/%s/issues/%d/dependencies/blocked_by", c.Repository, number)
	return refusedBy(a.GitHub.call(ctx, "POST", path, map[string]int64{"issue_id": id}, nil))
}

// WriteSplit writes the comment on the Story and gives its address.
func (a *Activities) WriteSplit(ctx context.Context, c Change, body string) (string, error) {
	return a.post(ctx, c, body)
}

// taskBody is the text of a Task's issue. before names the issues that have to be done before it. The agent's words are made
// harmless, so that they notify nobody, link or close no issue and add no heading.
func taskBody(t SplitTask, story int, before []string, run string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "**What it gives the Story:** %s\n", harmless(strings.TrimSpace(t.Gives)))
	if len(t.Assumes) > 0 {
		b.WriteString("\n## What it assumes\n")
		for _, a := range t.Assumes {
			fmt.Fprintf(&b, "- %s\n", oneLine(a))
		}
	}
	fmt.Fprintf(&b, "\n## Change\n%s\n", t.Change)
	if len(t.MustHold) > 0 {
		b.WriteString("\n## What must hold\n")
		for _, m := range t.MustHold {
			fmt.Fprintf(&b, "- %s\n", oneLine(m))
		}
	}
	if len(before) > 0 {
		b.WriteString("\n## Before it\n")
		for _, issue := range before {
			fmt.Fprintf(&b, "- %s\n", issue)
		}
	}
	if len(t.DoneWhen) > 0 {
		b.WriteString("\n## Done when\n")
		for _, d := range t.DoneWhen {
			fmt.Fprintf(&b, "- [ ] %s\n", oneLine(d))
		}
	}
	fmt.Fprintf(&b, "\n_Part of #%d. The factory's agent wrote this from the Story ([run](%s))._\n", story, run)
	return b.String()
}

// turnedDownBody is the whole comment on a Story that is turned down.
func turnedDownBody(reason, run string) string {
	return fmt.Sprintf("**The factory turned this Story down and filed no Task.** ([run](%s))\n\n%s\n", run, harmless(strings.TrimSpace(reason)))
}

// splitBody is the comment on the Story. A part that is empty is left out with its heading, but without a Task the first part
// says so.
func splitBody(cases []string, tasks []int, unclear []Unclear, run string) string {
	var b strings.Builder
	if len(cases) > 0 {
		b.WriteString("**What this Story would have changed**\n")
		for _, c := range cases {
			fmt.Fprintf(&b, "- %s\n", oneLine(c))
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "**The factory's agent split this Story into Tasks.** ([run](%s))\n\n**Tasks**\n", run)
	if len(tasks) == 0 {
		b.WriteString("No Task was filed.\n")
	}
	for _, n := range tasks {
		fmt.Fprintf(&b, "- #%d\n", n)
	}
	if len(unclear) > 0 {
		b.WriteString("\n**What is unclear**\n")
		for i, u := range unclear {
			fmt.Fprintf(&b, "%d. %s\n   I suggest: %s\n", i+1, oneLine(u.Question), oneLine(u.Suggestion))
		}
	}
	return b.String()
}
