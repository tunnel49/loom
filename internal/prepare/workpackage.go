package prepare

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/tunnel49/loom/internal/github"
)

// packageName is the name of the issue artifact that holds what an agent is told of the issue.
const packageName = "Work package"

// readIssue gives the title of issue ISSUE in REPOSITORY, an owner/name, and what the step's agent is told
// of the issue: the newest version of its work package. Both are empty when ISSUE is. It says in out
// which version that is, and refuses one that someone without Write in loom wrote.
func readIssue(getenv func(string) string, out io.Writer) (title, told string, err error) {
	if getenv("ISSUE") == "" {
		return "", "", nil
	}
	number, err := strconv.Atoi(getenv("ISSUE"))
	if err != nil {
		return "", "", fmt.Errorf("prepare: ISSUE: %w", err)
	}
	name := fmt.Sprintf("%s#%d", getenv("REPOSITORY"), number)
	path := fmt.Sprintf("/repos/%s/issues/%d", getenv("REPOSITORY"), number)
	var issue struct{ Title string }
	if err := github.Call(getenv, http.MethodGet, path, nil, &issue); err != nil {
		return "", "", fmt.Errorf("prepare: reading %s: %w", name, err)
	}
	artifact, latest, err := latestPackage(getenv, path)
	if err != nil {
		return "", "", fmt.Errorf("prepare: the work package of %s: %w", name, err)
	}
	by := latest.Actor.Login
	if err := checkWrite(getenv, by); err != nil {
		return "", "", fmt.Errorf("prepare: version %d of the work package of %s was written by %w", latest.Version, name, err)
	}
	if err := checkPackage(latest.Body); err != nil {
		return "", "", fmt.Errorf("prepare: the work package of %s %w", name, err)
	}
	fmt.Fprintf(out, "Work package of %s: artifact %d, version %d, by %s.\n", name, artifact, latest.Version, by)
	return issue.Title, strings.TrimSpace(latest.Body) + "\n", nil
}

// version is one version of an issue artifact. The login of a user GitHub no longer knows is empty.
type version struct {
	Version int
	Body    string
	Actor   struct{ Login string }
}

// latestPackage gives the number of the one work package of the issue at path, and its newest version.
func latestPackage(getenv func(string) string, path string) (number int, latest version, err error) {
	var artifacts []struct {
		Number int
		Name   string
	}
	if err := github.Call(getenv, http.MethodGet, path+"/artifacts?type=generic&per_page=100", nil, &artifacts); err != nil {
		return 0, latest, err
	}
	var found []int
	for _, a := range artifacts {
		if a.Name == packageName {
			found = append(found, a.Number)
		}
	}
	if len(found) != 1 {
		return 0, latest, fmt.Errorf("the issue has %d artifacts named %q, not one", len(found), packageName)
	}
	// The text and its writer from the same answer, so that nobody can change the text in between.
	var artifact struct{ Versions []version } // the newest first
	if err := github.Call(getenv, http.MethodGet, fmt.Sprintf("%s/artifacts/%d", path, found[0]), nil, &artifact); err != nil {
		return 0, latest, err
	}
	if len(artifact.Versions) == 0 {
		return 0, latest, fmt.Errorf("GitHub gives no version of artifact %d", found[0])
	}
	return found[0], artifact.Versions[0], nil
}

// fence is a line that opens a code block in Markdown, or closes it.
var fence = regexp.MustCompile("^(`{3,}|~{3,})")

// checkPackage checks that a work package has the headings of one and nothing else at their levels, text
// under all but the last, and a task list with nothing done yet. A line in a code block is no heading.
func checkPackage(text string) error {
	var headings []string
	under := map[string][]string{} // the lines under each heading, but the empty ones
	block := ""                    // what opened the code block the line is in
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		mark := fence.FindString(line)
		switch {
		case block == "" && (strings.HasPrefix(line, "# ") || strings.HasPrefix(line, "## ")):
			headings = append(headings, line)
			continue
		case block == "":
			block = mark
		case strings.HasPrefix(mark, block) && mark == line:
			block = ""
		}
		if line != "" && len(headings) > 0 {
			last := headings[len(headings)-1]
			under[last] = append(under[last], line)
		}
	}
	switch has := strings.Join(headings, ", "); has {
	case "# Work package, ## Goal, ## Scenarios, ## Tasks, ## Limits", "# Work package, ## Goal, ## Done when, ## Tasks, ## Limits":
	default:
		return fmt.Errorf("must have the headings # Work package, ## Goal, ## Scenarios or ## Done when, ## Tasks and ## Limits, "+
			"in that order and no other; it has: %s", cmp.Or(has, "none"))
	}
	for _, heading := range headings[1:3] {
		if len(under[heading]) == 0 {
			return fmt.Errorf("has nothing under %s", heading)
		}
	}
	open := false
	for _, line := range under["## Tasks"] {
		if strings.HasPrefix(strings.ToLower(line), "- [x] ") {
			return fmt.Errorf("has an item under ## Tasks that is done already: %s", line)
		}
		open = open || strings.HasPrefix(line, "- [ ] ")
	}
	if !open {
		return errors.New("has no open item, - [ ], under ## Tasks")
	}
	return nil
}

// checkWrite checks that user has at least the role Write in GITHUB_REPOSITORY, the repository of the
// run, which is the only one whose roles its token can read.
func checkWrite(getenv func(string) string, user string) error {
	if user == "" {
		return errors.New("a user GitHub no longer knows")
	}
	repo := getenv("GITHUB_REPOSITORY")
	var answer struct {
		RoleName string `json:"role_name"`
	}
	if err := github.Call(getenv, http.MethodGet, "/repos/"+repo+"/collaborators/"+url.PathEscape(user)+"/permission", nil, &answer); err != nil {
		return fmt.Errorf("%s, whose role in %s can't be read: %w", user, repo, err)
	}
	switch answer.RoleName {
	case "write", "maintain", "admin":
		return nil
	}
	return fmt.Errorf("%s, who lacks Write in %s (role: %s)", user, repo, answer.RoleName)
}
