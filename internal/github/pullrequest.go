package github

import (
	"fmt"
	"net/http"
	"strings"
)

// PullRequest is what the REST API tells of a pull request, so far as the steps need it.
type PullRequest struct {
	Number  int
	State   string // open or closed; a merged one is closed
	HTMLURL string `json:"html_url"`
	User    struct{ Login string }
	Base    struct{ Ref string }
	Head    struct {
		Ref  string
		SHA  string
		Repo struct {
			FullName string `json:"full_name"`
		}
	}
}

// FactoryPullRequests gives the pull requests of repo, an owner/name, that author, the App that finalize signs in as,
// opened to main for issue from a branch of the step implement, and whose branch has commit, the full ID of a commit,
// on it, or had it when the pull request was closed. A pull request that is closed without being merged is no longer
// listed by the commit, so those are read from the closed ones' newest page.
func FactoryPullRequests(getenv func(string) string, repo, author, issue, commit string) ([]PullRequest, error) {
	var found []PullRequest
	if err := Call(getenv, http.MethodGet, fmt.Sprintf("/repos/%s/commits/%s/pulls?per_page=100", repo, commit), nil, &found); err != nil {
		return nil, fmt.Errorf("reading the pull requests of commit %s in %s: %w", commit, repo, err)
	}
	var closed []PullRequest
	if err := Call(getenv, http.MethodGet, "/repos/"+repo+"/pulls?state=closed&sort=updated&direction=desc&per_page=100", nil, &closed); err != nil {
		return nil, fmt.Errorf("reading the closed pull requests of %s: %w", repo, err)
	}
	for _, p := range closed {
		if p.Head.SHA == commit {
			found = append(found, p)
		}
	}
	var ours []PullRequest
	seen := map[int]bool{}
	for _, p := range found {
		if !seen[p.Number] && p.Base.Ref == "main" && p.User.Login == author && p.Head.Repo.FullName == repo &&
			strings.HasPrefix(p.Head.Ref, "implement/"+issue+"-") {
			seen[p.Number] = true
			ours = append(ours, p)
		}
	}
	return ours, nil
}

// ChangedFiles gives the paths of the files that pull request number of repo changes, in the order GitHub lists them.
func ChangedFiles(getenv func(string) string, repo string, number int) ([]string, error) {
	var paths []string
	for page := 1; page <= 30; page++ {
		var files []struct{ Filename string }
		if err := Call(getenv, http.MethodGet, fmt.Sprintf("/repos/%s/pulls/%d/files?per_page=100&page=%d", repo, number, page), nil, &files); err != nil {
			return nil, fmt.Errorf("reading the files of pull request %d in %s: %w", number, repo, err)
		}
		for _, f := range files {
			paths = append(paths, f.Filename)
		}
		if len(files) < 100 {
			break
		}
	}
	return paths, nil
}
