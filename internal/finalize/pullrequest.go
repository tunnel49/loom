package finalize

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/github"
	"github.com/tunnel49/loom/internal/prtext"
	"github.com/tunnel49/loom/internal/result"
)

// HandedOn is what a run hands on, in HandedOnFile, for the workflow that merges its pull request.
type HandedOn struct {
	Repository string      `json:"repository"` // owner/name
	Number     int         `json:"number"`     // the pull request's
	Commit     string      `json:"commit"`     // the full ID of the commit it pushed
	Step       string      `json:"step"`
	Issue      json.Number `json:"issue"`
	Title      string      `json:"title,omitempty"` // the pull request's, as opened
}

// HandedOnFile is the only file of the run's artifact pull-request.
const HandedOnFile = "pull-request.json"

// OpenPullRequest is the job's second part, once Main has passed the patch, and gives the job's exit
// code. It pushes the changes that Main left in the index of COMMIT_DIR to a branch of step STEP's own in
// REPOSITORY, an owner/name, and opens a pull request that closes the step's issue there, ISSUE, or for the step propose only refers to it. The step fix adds its commit to the pull request it works on instead (pushFix). It works
// with GH_TOKEN, a token of the App APP_SLUG. Which pull request it is and the commit it pushed go to
// UPLOAD_DIR as pull-request.json, for the workflow that merges it. What came of it goes to out as one annotation.
func OpenPullRequest(getenv func(string) string, out io.Writer) int {
	address, warnings, err := openPullRequest(getenv)
	if err != nil {
		annotate(out, "error", err.Error())
		return 1
	}
	for _, warning := range warnings {
		annotate(out, "warning", warning.Error())
	}
	annotate(out, "notice", "The pull request: "+address)
	return 0
}

func openPullRequest(getenv func(string) string) (address string, warnings []error, err error) {
	bot := getenv("APP_SLUG") + "[bot]"
	var user struct{ ID int }
	if err := github.Call(getenv, http.MethodGet, "/users/"+url.PathEscape(bot), nil, &user); err != nil {
		return "", nil, fmt.Errorf("finalize: reading the user %s: %w", bot, err)
	}
	repo, title := getenv("REPOSITORY"), title(getenv("STEP"), getenv("ISSUE_TITLE"))
	ready, err := readyTexts(getenv)
	if err != nil {
		return "", nil, fmt.Errorf("finalize: nothing is pushed: %w", err)
	}
	if ready != nil {
		title = ready.Title
	}
	if getenv("STEP") == definition.Fix {
		return pushFix(getenv, repo, title, bot, user.ID)
	}
	branch := fmt.Sprintf("%s/%s-%s", getenv("STEP"), getenv("ISSUE"), slug(getenv("ISSUE_TITLE")))
	message, told := builtMessage(getenv, title)
	commit, err := result.Push(getenv("COMMIT_DIR"), result.Remote{URL: getenv("GITHUB_SERVER_URL") + "/" + repo, Token: getenv("GH_TOKEN")},
		branch, result.Commit{
			// The address by which GitHub knows the App as the author.
			Name: bot, Email: fmt.Sprintf("%d+%s@users.noreply.github.com", user.ID, bot), Message: message,
		})
	if err != nil {
		return "", nil, fmt.Errorf("finalize: pushing to %s in %s: %w", branch, repo, err)
	}
	var opened struct {
		HTMLURL string `json:"html_url"`
		Number  int
	}
	err = github.Call(getenv, http.MethodPost, "/repos/"+repo+"/pulls", map[string]string{
		"title": title, "head": branch, "base": "main", "body": description(getenv, ready),
	}, &opened)
	if err != nil {
		return "", nil, fmt.Errorf("finalize: opening the pull request in %s: %w\nThe branch %s was pushed: delete it before you run the step again", repo, err, branch)
	}
	handedTitle := "" // only a proposal's, for the request to record its design
	if getenv("STEP") == definition.Propose {
		handedTitle = title
	}
	handOn, err := json.Marshal(HandedOn{repo, opened.Number, commit, getenv("STEP"), json.Number(getenv("ISSUE")), handedTitle})
	if err != nil {
		return "", nil, err
	}
	if err := os.WriteFile(filepath.Join(getenv("UPLOAD_DIR"), HandedOnFile), append(handOn, '\n'), 0o644); err != nil {
		return "", nil, fmt.Errorf("finalize: %s is open, but the run can't hand it on: %w", opened.HTMLURL, err)
	}
	return opened.HTMLURL, append(told, warn(comment(getenv, repo, opened.Number))...), nil
}

// builtMessage gives the message of the commit that is pushed for the step, from the index of COMMIT_DIR: the tree that Push commits
// is the one that git writes from it now. It gives the warnings for what it couldn't read.
func builtMessage(getenv func(string) string, title string) (string, []error) {
	if getenv("STEP") != definition.Implement {
		return title, nil
	}
	tree, err := exec.Command("git", "-C", getenv("COMMIT_DIR"), "write-tree").Output()
	if err != nil {
		return title, []error{fmt.Errorf("finalize: the commit's tree couldn't be read, so its message is the title alone: %w", err)}
	}
	message, err := commitMessage(getenv, title, strings.TrimSpace(string(tree)))
	return message, warn(err)
}

// warn gives err as a list of warnings, none if it is nil.
func warn(err error) []error {
	if err == nil {
		return nil
	}
	return []error{err}
}

// pushFix adds the patch in the index of COMMIT_DIR, as one more commit, to the branch of the open pull request of the
// factory's for ISSUE whose head is the commit checked out there, and hands that pull request on. It opens no other, and
// leaves the title and description of this one. Nothing is pushed if the pull request has moved or isn't open. Once it is
// pushed, the agent's answers go in the pull request's threads (threads.go).
func pushFix(getenv func(string) string, repo, title, bot string, botID int) (address string, warnings []error, err error) {
	out, err := exec.Command("git", "-C", getenv("COMMIT_DIR"), "rev-parse", "HEAD").Output()
	if err != nil {
		return "", nil, fmt.Errorf("finalize: reading the step's commit: %w", err)
	}
	start := strings.TrimSpace(string(out))
	found, err := github.FactoryPullRequests(getenv, repo, bot, getenv("ISSUE"), start)
	if err != nil {
		return "", nil, fmt.Errorf("finalize: %w", err)
	}
	var fixed *github.PullRequest
	for i, p := range found {
		if p.State == "open" && p.Head.SHA == start {
			fixed = &found[i]
			break
		}
	}
	if fixed == nil {
		if len(found) == 0 {
			return "", nil, fmt.Errorf("finalize: commit %s: no pull request of the factory's for %s#%s has it, so nothing is pushed", start, repo, getenv("ISSUE"))
		}
		for _, p := range found {
			if p.State == "open" {
				return "", nil, fmt.Errorf("finalize: %s has moved: its newest commit is %s, not the step's %s, so nothing is pushed", p.HTMLURL, p.Head.SHA, start)
			}
		}
		return "", nil, fmt.Errorf("finalize: %s is no longer open, so nothing is pushed", found[0].HTMLURL)
	}
	commit, err := result.Push(getenv("COMMIT_DIR"), result.Remote{URL: getenv("GITHUB_SERVER_URL") + "/" + repo, Token: getenv("GH_TOKEN")},
		fixed.Head.Ref, result.Commit{
			Name: bot, Email: fmt.Sprintf("%d+%s@users.noreply.github.com", botID, bot), Message: title,
		})
	if err != nil {
		return "", nil, fmt.Errorf("finalize: pushing to %s in %s, which may have moved since the step began: %w", fixed.Head.Ref, repo, err)
	}
	handOn, err := json.Marshal(HandedOn{repo, fixed.Number, commit, getenv("STEP"), json.Number(getenv("ISSUE")), ""})
	if err != nil {
		return "", nil, err
	}
	if err := os.WriteFile(filepath.Join(getenv("UPLOAD_DIR"), HandedOnFile), append(handOn, '\n'), 0o644); err != nil {
		return "", nil, fmt.Errorf("finalize: %s has the commit, but the run can't hand it on: %w", fixed.HTMLURL, err)
	}
	warnings = warn(comment(getenv, repo, fixed.Number))
	return fixed.HTMLURL, append(warnings, answerThreads(getenv, repo, fixed, commit, bot)...), nil
}

// comment puts the agent's report, which the first run left in RUNNER_TEMP, in a comment on pull request
// number. It gives why it couldn't, which doesn't undo the pull request.
func comment(getenv func(string) string, repo string, number int) error {
	report, err := os.ReadFile(filepath.Join(getenv("RUNNER_TEMP"), ReportFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("finalize: the pull request is open, but without the agent's report: %w", err)
	}
	err = github.Call(getenv, http.MethodPost, fmt.Sprintf("/repos/%s/issues/%d/comments", repo, number),
		map[string]string{"body": result.PullRequestBody(string(report))}, &struct{}{})
	if err != nil {
		return fmt.Errorf("finalize: the pull request is open, but its comment with the agent's report wasn't made: %w", err)
	}
	return nil
}

// titleLimit is the most characters of a pull request's title (docs/conventions.md).
const titleLimit = 60

// title makes the pull request's title, a Conventional Commit header, from its issue's: of type docs for a
// proposal, fix for a fix, feat for any other step.
func title(step, issue string) string {
	issue = strings.TrimRight(issue, ". ")
	// A first word such as HTTP stays as it is.
	first, size := utf8.DecodeRuneInString(issue)
	if second, _ := utf8.DecodeRuneInString(issue[size:]); !unicode.IsUpper(second) {
		issue = string(unicode.ToLower(first)) + issue[size:]
	}
	prefix := "feat: "
	if step == definition.Fix {
		prefix = "fix: "
	}
	if step == definition.Propose {
		prefix = "docs: propose "
	}
	if step == definition.Record {
		prefix = "docs: record "
	}
	title := []rune(prefix + issue)
	if len(title) <= titleLimit {
		return string(title)
	}
	cut := string(title[:titleLimit]) // one more than fits beside the …, to see where its last word ends
	return strings.TrimRight(cut[:strings.LastIndex(cut, " ")], " ,;:.") + "…"
}

// slug makes the readable end of a branch's name from an issue's title.
func slug(title string) string {
	words := strings.FieldsFunc(strings.ToLower(title), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	})
	return strings.Join(words, "-")
}

// description is the pull request's, which becomes the commit message on main (docs/conventions.md).
// It holds nothing the agent wrote, but for the What and the Why of a proposal and a record, made harmless (ready,
// internal/prtext): in a commit message, a "Closes #1" counts wherever it is.
func description(getenv func(string) string, ready *prtext.Ready) string {
	server, repo, issue := getenv("GITHUB_SERVER_URL"), getenv("REPOSITORY"), getenv("ISSUE")
	run := fmt.Sprintf("%s/%s/actions/runs/%s", server, getenv("GITHUB_REPOSITORY"), getenv("GITHUB_RUN_ID"))
	if getenv("STEP") == definition.Propose {
		return fmt.Sprintf(`%s## What
%s

## Why
%s

[%s#%s](%s/%s/issues/%s) is the Task. Merging this pull request approves the change to be built. The Task stays open until the pull request that builds the change is merged.

## How
An agent wrote the change, in the step %s of [this run](%s). Its report, if it left one, is in a comment on this pull request; it is also at the end of its output in the log of the job act.

## Testing
This repository's ci runs OpenSpec's validation on the pull request.

Refs %s#%s
`, listen(getenv), ready.What, ready.Why, repo, issue, server, repo, issue, getenv("STEP"), run, repo, issue)
	}
	if getenv("STEP") == definition.Record {
		return fmt.Sprintf(`## What
%s

## Why
%s

[%s#%s](%s/%s/issues/%s) is the issue that settles this. Merging this pull request makes the decision.

## How
An agent wrote the record, in the step %s of [this run](%s). Its report, if it left one, is in a comment on this pull request; it is also at the end of its output in the log of the job act.

## Testing
Nothing of it is run. A person reads the record against the issue before approving it.

Closes %s#%s
`, ready.What, ready.Why, repo, issue, server, repo, issue, getenv("STEP"), run, repo, issue)
	}
	why := fmt.Sprintf("[%s#%s](%s/%s/issues/%s) asks for it.", repo, issue, server, repo, issue)
	// The reason is the Why of a proposal that a person approved on main, from the first run: not from the agent.
	if reason, err := os.ReadFile(filepath.Join(getenv("RUNNER_TEMP"), ReasonFile)); err == nil && strings.TrimSpace(string(reason)) != "" {
		why = fmt.Sprintf("%s\n\n[%s#%s](%s/%s/issues/%s) asks for it.", strings.TrimSpace(string(reason)), repo, issue, server, repo, issue)
	}
	return fmt.Sprintf(`## What
%s

## Why
%s

## How
An agent made the change, in the step %s of [this run](%s). Its report, if it left one, is in a comment on this pull request; it is also at the end of its output in the log of the job act.
%s
## Testing
What the agent tested is in its report. This repository's ci runs on the pull request.

Closes %s#%s
`, getenv("ISSUE_TITLE"), why, getenv("STEP"), run, notArchivedSection(getenv), repo, issue)
}

// pageOf is the address of the page where the design of issue in repository, a name without its owner, is read aloud.
func pageOf(repository string, issue string) string {
	return fmt.Sprintf("https://tunnel49.github.io/starling/%s-%s.html", repository, issue)
}

// listen is the first paragraph, with its blank line after it, that links the page of the design of a proposal whose
// patch has a design.md. It is empty when there is none, or when it can't be told.
func listen(getenv func(string) string) string {
	has, err := stagedDesign(getenv("COMMIT_DIR"))
	if err != nil || !has {
		return ""
	}
	_, name, _ := strings.Cut(getenv("REPOSITORY"), "/")
	return fmt.Sprintf("Listen to the design: %s (the page comes a few minutes after this pull request).\n\n", pageOf(name, getenv("ISSUE")))
}
