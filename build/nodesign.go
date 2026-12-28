package build

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// The Activities that say why there is no design, by the names that Temporal's page shows.
const (
	noReasonType = "Read why the step wrote no design"
	noDesignType = "Say on the issue why there is no design"
)

// noDesignMark begins the factory's comment on an issue when its flow wrote no design. It counts only in a comment on one of
// loom's issues that github-actions[bot] was the last to write. It is written down in internal/prepare too, since the two are
// modules of their own.
const noDesignMark = "<!-- loom:no-design"

// login is what GitHub allows as a person's login: letters, digits and hyphens, and underscores in an enterprise's. An App's
// name ends in [bot], which doesn't match.
var login = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,59}$`)

// askedBy gives who asked for the flow, as the job's environment says: the one who started the run of the job or ran it
// again, unless that is an App, and then the one that the workflow named in ASKED_BY. Nobody when it names no person.
func askedBy(getenv func(string) string) string {
	who := getenv("GITHUB_TRIGGERING_ACTOR")
	if strings.HasSuffix(who, "[bot]") {
		who = getenv("ASKED_BY")
	}
	if !login.MatchString(who) {
		return ""
	}
	return who
}

// noReason is what the step propose hands on when it wrote nothing (the artifact no-change).
type noReason struct {
	Reason string `json:"reason"`
}

// NoDesign is what the comment on the issue says: who asked, the try, the reason if the agent gave one, and the run to link.
type NoDesign struct {
	Try     string // the ID of the flow's run in Temporal
	AskedBy string // empty when nobody is known
	Reason  string // the agent's, or empty
	Run     string // the step's run, or empty when the flow knows none
}

// sayNoDesign comments on the Task's issue why no design was written, and gives what to add to the flow's failure when the
// comment can't be written. step is the run that failed, which has no ID when none was started. It writes nothing for an
// issue that isn't loom's, and none when the flow is cancelled.
func sayNoDesign(ctx workflow.Context, c Change, step run) (string, error) {
	if c.Repository != discussRepository {
		return "", nil
	}
	say := NoDesign{Try: workflow.GetInfo(ctx).WorkflowExecution.RunID, AskedBy: c.AskedBy, Run: step.URL}
	if step.ID != 0 {
		var found string
		reading := labelled(every(ctx, 15*time.Second, 2*time.Minute), "Read why the step wrote no design")
		if err := workflow.ExecuteActivity(reading, noReasonType, step.ID).Get(ctx, &found); err != nil {
			if ctx.Err() != nil || temporal.IsCanceledError(err) {
				return "", err
			}
		} else {
			say.Reason = found
		}
	}
	saying := labelled(every(ctx, 10*time.Second, 2*time.Minute), "Say on "+c.String()+" why there is no design")
	if err := workflow.ExecuteActivity(saying, noDesignType, c, say).Get(ctx, nil); err != nil {
		if ctx.Err() != nil || temporal.IsCanceledError(err) {
			return "", err
		}
		return "; the comment on the issue can't be written: " + Reason(err), nil
	}
	return "", nil
}

// NoDesignReason gives the reason that the run of the step propose handed on, or nothing when it handed on none: a run
// without the artifact has none, and asking again gains nothing.
func (a *Activities) NoDesignReason(ctx context.Context, id int64) (string, error) {
	data, err := a.GitHub.artifact(ctx, id, "no-change", "no-change.json")
	var none *noArtifact
	if errors.As(err, &none) || errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var r noReason
	if err := json.Unmarshal(data, &r); err != nil {
		return "", nil // not in its form: it is as if there were none
	}
	return strings.TrimSpace(r.Reason), nil
}

// SayNoDesign writes the comment on the issue, unless the comment of this try is there already. A try that is repeated
// because GitHub's reply was lost, or that another job goes on with, finds it.
func (a *Activities) SayNoDesign(ctx context.Context, c Change, say NoDesign) error {
	all, err := a.comments(ctx, c)
	if err != nil {
		return refusedBy(err)
	}
	first := noDesignBody(NoDesign{Try: say.Try}, a.Job)
	first, _, _ = strings.Cut(first, "\n")
	for _, m := range all {
		line, _, _ := strings.Cut(m.Body, "\n")
		if m.writer().rest() == "github-actions[bot]" && strings.TrimSpace(line) == first {
			return nil
		}
	}
	_, err = a.post(ctx, c, noDesignBody(say, a.Job))
	return err
}

// noDesignBody is the comment. job is the run of the flow's own job, which it links when it knows no run of the step.
func noDesignBody(say NoDesign, job string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s try: %s -->\n", noDesignMark, say.Try)
	the := "The factory"
	if login.MatchString(say.AskedBy) {
		b.WriteString("@" + say.AskedBy + " ")
	}
	run := say.Run
	if run == "" {
		run = job
	}
	if say.Reason != "" {
		fmt.Fprintf(&b, "%s wrote no design, and its agent says why", the)
		if run != "" {
			fmt.Fprintf(&b, " ([run](%s))", run)
		}
		fmt.Fprintf(&b, ":\n\n%s\n", harmless(strings.TrimSpace(say.Reason)))
		return b.String()
	}
	fmt.Fprintf(&b, "%s wrote no design: its step failed, and there is no reason from the agent.", the)
	if run != "" {
		fmt.Fprintf(&b, " [The run](%s) shows what happened.", run)
	}
	b.WriteString("\n")
	return b.String()
}

// The Activity that starts the flow task from an answer, by its name on Temporal's page.
const startTaskType = "Start the flow task"

// StartTask starts build.yaml with the flow task for the Task, as asked for by who wrote the answer, and gives the ID of
// its run. It asks GitHub once.
func (a *Activities) StartTask(ctx context.Context, c Change, asked string) (int64, error) {
	inputs := map[string]string{"flow": "task", "repository": c.Repository, "issue": fmt.Sprint(c.Issue)}
	if login.MatchString(asked) {
		inputs["asked-by"] = asked
	}
	id, err := a.GitHub.startBuild(ctx, inputs)
	return id, refusedBy(err)
}
