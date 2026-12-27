package finalize

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tunnel49/loom/internal/answers"
	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/github"
)

// AnswersFile is where the first run leaves the agent's answers to the reviewers' threads, decrypted and checked, in
// RUNNER_TEMP, for the second run, like ReportFile.
const AnswersFile = "answers.json"

// answerLimit is the most bytes of the agent's words that an answer holds.
const answerLimit = 16 << 10

// keepAnswers decrypts the agent's answers, if d asks for them and the act job handed them on, into RUNNER_TEMP, and
// fails if they aren't in their form. Otherwise it removes what an earlier use of the folder left.
func keepAnswers(getenv func(string) string, d definition.Definition) error {
	path := filepath.Join(getenv("RUNNER_TEMP"), AnswersFile)
	if _, err := os.Stat(filepath.Join(getenv("ARTIFACT_DIR"), "answers.sealed")); !d.Answers || errors.Is(err, os.ErrNotExist) {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	} else if err != nil {
		return err
	}
	data, err := open(getenv, "answers")
	if err != nil {
		return err
	}
	if _, err := answers.ParseAnswers(data); err != nil {
		return fmt.Errorf("finalize: %w", err)
	}
	return os.WriteFile(path, data, 0o600)
}

// answerThreads writes the agent's answers, which the first run left, in the threads of pull request fixed, after the
// step pushed commit to it, and resolves those that are fixed (spec step-result). It acts on no thread that isn't an open
// one on the pull request that the App bot started, and resolves none that anyone but bot has written in. What it can't do
// is a warning, and never fails the job.
func answerThreads(getenv func(string) string, repo string, fixed *github.PullRequest, commit, bot string) []error {
	data, err := os.ReadFile(filepath.Join(getenv("RUNNER_TEMP"), AnswersFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err == nil {
		var given []answers.Answer
		if given, err = answers.ParseAnswers(data); err == nil {
			return writeAnswers(getenv, repo, fixed, commit, bot, given)
		}
	}
	return []error{fmt.Errorf("finalize: the threads are left as they are: the agent's answers can't be read: %w", err)}
}

func writeAnswers(getenv func(string) string, repo string, fixed *github.PullRequest, commit, bot string, given []answers.Answer) []error {
	threads, err := github.ReviewThreads(getenv, repo, fixed.Number)
	if err != nil {
		return []error{fmt.Errorf("finalize: the threads are left as they are: %w", err)}
	}
	byFirst := map[int64]github.ReviewThread{}
	for _, t := range threads {
		byFirst[t.First] = t
	}
	var warnings []error
	dealt := map[int64]bool{}
	for _, a := range given {
		t, found := byFirst[a.Thread]
		why := ""
		switch {
		case dealt[a.Thread]:
			why = "has been answered already"
		case !found:
			why = "is no thread on the pull request"
		case t.Resolved:
			why = "is resolved"
		case t.Starter != bot:
			why = "wasn't started by the factory's App"
		}
		if why != "" {
			warnings = append(warnings, fmt.Errorf("finalize: the agent's answer for thread %d is left out: it %s %s", a.Thread, why, fixed.HTMLURL))
			continue
		}
		dealt[a.Thread] = true
		if err := github.Reply(getenv, repo, fixed.Number, a.Thread, answerBody(getenv, repo, commit, a)); err != nil {
			warnings = append(warnings, fmt.Errorf("finalize: the answer in the thread %s isn't written, and it stays open: %w", t.URL, err))
			continue
		}
		if a.State != answers.Fixed {
			continue
		}
		if !t.Whole || slices.ContainsFunc(t.Writers, func(w string) bool { return w != bot }) {
			continue // a person has written in it: they decide
		}
		if err := github.Resolve(getenv, t.ID); err != nil {
			warnings = append(warnings, fmt.Errorf("finalize: the thread %s has its answer but isn't resolved: %w", t.URL, err))
		}
	}
	for _, t := range threads {
		if !t.Resolved && t.Starter == bot && !dealt[t.First] {
			warnings = append(warnings, fmt.Errorf("finalize: the agent gave no answer in the thread %s, which stays open", t.URL))
		}
	}
	return warnings
}

// answerBody is the comment that answers a thread: what the agent says of it, in a code fence that its words can't
// close, so that nothing in them acts as GitHub's text (a mention, a closing keyword, an image).
func answerBody(getenv func(string) string, repo, commit string, a answers.Answer) string {
	server := getenv("GITHUB_SERVER_URL")
	run := fmt.Sprintf("%s/%s/actions/runs/%s", server, getenv("GITHUB_REPOSITORY"), getenv("GITHUB_RUN_ID"))
	says := "The agent says that this is **fixed**"
	if a.State != answers.Fixed {
		says = "The agent says that this is **for a person**"
	}
	words, cut := a.Words, false
	if len(words) > answerLimit {
		words, cut = strings.ToValidUTF8(words[:answerLimit], ""), true
	}
	fence := "```"
	for strings.Contains(words, fence) {
		fence += "`"
	}
	body := fmt.Sprintf("%s, in [%s](%s/%s/commit/%s) of [this run](%s). Its words:\n\n%s\n%s\n%s", says, commit[:min(len(commit), 7)], server, repo, commit, run, fence, words, fence)
	if cut {
		body += fmt.Sprintf("\n\nThe words are cut after %d KiB.", answerLimit>>10)
	}
	return body
}
