package prepare

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/github"
)

// readIssue gives the title of issue ISSUE in REPOSITORY, an owner/name, and what the step's agent is told
// of the issue: the OpenSpec change it names, from the checkout in COMMIT_DIR, or, when it names none, its
// title and text, and the name of that change, empty when it names none. For the step propose it is always the title and text, with the name of the change, and an issue
// that names none is refused. Both are empty when ISSUE is. It refuses an issue that someone without Write in loom was the last to write: that
// one stands for all of it. The exception is an issue of loom's that github-actions[bot] opened and nobody has written since (factoryFiled).
//
// With subIssues, it ends with the issue's sub-issues (subissues.go). With discussion, the text ends with the Task's discussion (discussion.go), and an ISSUE is needed. What is left out
// of it is named in out. readTo is the address of the newest comment that the discussion holds, empty when it holds none.
func readIssue(getenv func(string) string, out io.Writer, discussion, subIssues bool, placed Placed) (title, text, change, readTo string, err error) {
	if getenv("ISSUE") == "" {
		if discussion {
			return "", "", "", "", errors.New("prepare: the step asks for the Task's discussion, and there is no issue to read it on")
		}
		return "", "", "", "", nil
	}
	repo := getenv("REPOSITORY")
	number, err := strconv.Atoi(getenv("ISSUE"))
	if err != nil {
		return "", "", "", "", fmt.Errorf("prepare: ISSUE: %w", err)
	}
	if getenv("SIGNATURE_NEEDED") == "true" {
		return readSigned(getenv, out, repo, number, discussion, placed)
	}
	owner, name, _ := strings.Cut(repo, "/")
	var answer struct {
		Data struct {
			Repository struct {
				Issue issue
			}
		}
	}
	err = github.Call(getenv, http.MethodPost, "/graphql", map[string]any{
		"query":     issueQuery,
		"variables": map[string]any{"owner": owner, "name": name, "number": number},
	}, &answer)
	if err != nil {
		return "", "", "", "", fmt.Errorf("prepare: reading %s#%d: %w", repo, number, err)
	}
	i := answer.Data.Repository.Issue
	writer, at := i.last()
	if factoryFiled(getenv, i) {
		// Loom's own workflows filed it and nobody has written it since: every workflow is loom's.
	} else if err := checkWrite(getenv, writer.restLogin()); err != nil {
		return "", "", "", "", fmt.Errorf("prepare: %s#%d was last written by %w", repo, number, err)
	}
	var said string
	if discussion {
		if said, readTo, err = readDiscussion(getenv, out, number, at, false); err != nil {
			return "", "", "", "", err
		}
	}
	if subIssues {
		subs, err := readSubIssues(getenv, out, number)
		if err != nil {
			return "", "", "", "", err
		}
		said += subs
	}
	if getenv("STEP") == definition.Propose {
		change, _ := changeNamed(i.Body)
		if !definition.ChangeName.MatchString(change) || change == "archive" {
			return "", "", "", "", fmt.Errorf("prepare: %s#%d has %q under ## Change, which is no change's name, so the step %s has no change to write", repo, number, change, definition.Propose)
		}
		return i.Title, fmt.Sprintf("The Task to write the OpenSpec Change %s for, %s#%d:\n\n# %s\n\n%s\n", change, repo, number, i.Title, i.Body) + said, "", readTo, nil
	}
	// The steps record and discuss need the issue's own text: the decision is settled there, and the discussion is on it, not
	// on a change it may name, which the commit may not have yet.
	if change, ok := changeNamed(i.Body); ok && getenv("STEP") != definition.Record && getenv("STEP") != definition.Discuss {
		if !definition.ChangeName.MatchString(change) {
			return "", "", "", "", fmt.Errorf("prepare: %s#%d has %q under ## Change, which is no change's name", repo, number, change)
		}
		told, err := readChange(getenv("COMMIT_DIR"), getenv("STEP"), change)
		if err != nil {
			return "", "", "", "", fmt.Errorf("prepare: %s#%d names the change %s, which the commit lacks: %w", repo, number, change, err)
		}
		return i.Title, fmt.Sprintf("The OpenSpec Change to build, %s, for %s#%d:\n%s", change, repo, number, told) + taskOf(repo, number, i, discussion) + said, change, readTo, nil
	}
	return i.Title, fmt.Sprintf("The issue to work on, %s#%d:\n\n# %s\n\n%s\n", repo, number, i.Title, i.Body) + said, "", readTo, nil
}

// inPlace and stale are what an agent is told of an approved change that is in the specifications (spec approved-change).
const (
	inPlace = "This change is in the specifications already: the files that you find have it. You have nothing to copy."
	stale   = "The pull request's newest commit didn't have it as it was approved last, so what was built there may not fit it."
)

// readSigned is readIssue for a step that needs a signed copy of its Task: what the agent is told of the Task is the title, the
// text and the change of the copy that SIGNED_TITLE, SIGNED_FILE and SIGNED_CHANGE give, character for character, and the
// issue itself is not read, so that nobody's last edit of it matters. The change it gives back is always empty: an OpenSpec change
// that the approved text names is only text. The issue never takes the place of a copy that is missing.
func readSigned(getenv func(string) string, out io.Writer, repo string, number int, discussion bool, placed Placed) (title, text, change, readTo string, err error) {
	missing := func(why string) error {
		return fmt.Errorf("prepare: the signed copy of %s#%d is missing or can't be read: %s", repo, number, why)
	}
	title = getenv("SIGNED_TITLE")
	if title == "" {
		return "", "", "", "", missing("it has no title")
	}
	if getenv("SIGNED_FILE") == "" {
		return "", "", "", "", missing("no file with its text is given")
	}
	body, err := os.ReadFile(getenv("SIGNED_FILE"))
	if err != nil {
		return "", "", "", "", missing(err.Error())
	}
	told := fmt.Sprintf("The Task to work on, %s#%d, as it was approved:\n\n# %s\n\n%s\n\n", repo, number, title, body)
	if getenv("SIGNED_CHANGE") == "" {
		told += "The Task changes no specification.\n"
	} else {
		approved, err := os.ReadFile(getenv("SIGNED_CHANGE"))
		if err != nil {
			return "", "", "", "", missing(err.Error())
		}
		told += "The Task's change to the specifications, as it was approved. It holds files, each with its path between backticks on a line of its own and a block below it. In a feature file, marks say what is new, replaced or gone. Any other file is given whole.\n\n" + string(approved) + "\n"
		if placed.In {
			told += "\n" + inPlace
			if placed.Stale {
				told += " " + stale
			}
			told += "\n"
		}
	}
	if discussion {
		said, to, err := readDiscussion(getenv, out, number, "", true)
		if err != nil {
			return "", "", "", "", err
		}
		told += said
		readTo = to
	}
	return title, told, "", readTo, nil
}

// factoryFiled says whether i is an issue of GITHUB_REPOSITORY, loom's own, where every workflow is loom's, that
// github-actions[bot], which is what a workflow's own token writes as, opened and that nobody has changed or renamed since.
func factoryFiled(getenv func(string) string, i issue) bool {
	writer, at := i.last()
	return getenv("REPOSITORY") == getenv("GITHUB_REPOSITORY") && writer.restLogin() == "github-actions[bot]" && at == i.CreatedAt && i.Author == writer
}

// taskOf gives the issue's title and text as the last of what the agent is told, when it is given the discussion and
// the text above holds the change in their place.
func taskOf(repo string, number int, i issue, discussion bool) string {
	if !discussion {
		return ""
	}
	return fmt.Sprintf("\nThe Task's issue, %s#%d, which the Change above was written for:\n\n# %s\n\n%s\n", repo, number, i.Title, i.Body)
}

// issueQuery asks for an issue's text and who wrote it at once, so that nobody can change the text in
// between.
const issueQuery = `query($owner: String!, $name: String!, $number: Int!) {
  repository(owner: $owner, name: $name) {
    issue(number: $number) {
      ` + issueFields + `
    }
  }
}`

// issueFields are the fields of an issue that say what it says and who wrote it last.
const issueFields = `title body
      createdAt author { __typename login } lastEditedAt editor { __typename login }
      timelineItems(last: 1, itemTypes: RENAMED_TITLE_EVENT) {
        nodes { ... on RenamedTitleEvent { createdAt actor { __typename login } } }
      }`

// issue is GitHub's answer to issueQuery. Its times are RFC 3339 in UTC, so they sort as text; one that
// is null is empty, as is the login of a user GitHub no longer knows.
type issue struct {
	Title, Body   string
	CreatedAt     string
	Author        user
	LastEditedAt  string
	Editor        user
	TimelineItems struct {
		Nodes []struct {
			CreatedAt string
			Actor     user
		}
	}
}

type user struct {
	Typename string `json:"__typename"` // Bot for an App's user, if the query asks for it
	Login    string
}

// restLogin gives the user's login as REST knows it. GraphQL leaves out the [bot] at the end of an App's, and REST
// answers that there is no such user without it.
func (u user) restLogin() string {
	if u.Typename == "Bot" {
		return u.Login + "[bot]"
	}
	return u.Login
}

// lastWritingUser gives the last one to open the issue, change its text or rename it.
func (i issue) lastWritingUser() user {
	writer, _ := i.last()
	return writer
}

// last is lastWritingUser and when that was.
func (i issue) last() (writer user, at string) {
	last, at := i.Author, i.CreatedAt
	if i.LastEditedAt > at {
		last, at = i.Editor, i.LastEditedAt
	}
	for _, renamed := range i.TimelineItems.Nodes {
		if renamed.CreatedAt > at {
			last, at = renamed.Actor, renamed.CreatedAt
		}
	}
	return last, at
}

// checkWrite checks that user has at least the role Write in GITHUB_REPOSITORY, the repository of the
// run, which is the only one whose roles its token can read.
func checkWrite(getenv func(string) string, user string) error {
	if user == "" {
		return errors.New("a user GitHub no longer knows")
	}
	role, err := roleOf(getenv, user)
	if err != nil {
		return err
	}
	if !writes(role) {
		return fmt.Errorf("%s, who lacks Write in %s (role: %s)", user, getenv("GITHUB_REPOSITORY"), role)
	}
	return nil
}

// roleOf gives the role of user in GITHUB_REPOSITORY. An App's user has the role none.
func roleOf(getenv func(string) string, user string) (string, error) {
	repo := getenv("GITHUB_REPOSITORY")
	var answer struct {
		RoleName string `json:"role_name"`
	}
	if err := github.Call(getenv, http.MethodGet, "/repos/"+repo+"/collaborators/"+url.PathEscape(user)+"/permission", nil, &answer); err != nil {
		return "", fmt.Errorf("%s, whose role in %s can't be read: %w", user, repo, err)
	}
	return answer.RoleName, nil
}

// writes tells whether role is Write or more.
func writes(role string) bool { return role == "write" || role == "maintain" || role == "admin" }
