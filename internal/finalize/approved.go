package finalize

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tunnel49/loom/internal/approvedchange"
	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/result"
)

// approvedFile is what prepare handed on: the approved change and the commit on main that it goes into, sealed.
const approvedFile = "approved-change"

// approvedOf gives what prepare put in, when the step is implement or fix, and is given it by both ways: the file that the act job
// passed on and APPROVED_CHANGE, its SHA-256. It is nil when neither is there. When one of the two is there without the other,
// or they don't agree, it is an error: this isn't the change that prepare put in (spec approved-change).
func approvedOf(d definition.Definition, getenv func(string) string) (*approvedchange.Handed, error) {
	if d.Result != "" || (getenv("STEP") != definition.Implement && getenv("STEP") != definition.Fix) {
		return nil, nil
	}
	want := getenv("APPROVED_CHANGE")
	_, err := os.Stat(filepath.Join(getenv("ARTIFACT_DIR"), approvedFile+".sealed"))
	switch {
	case errors.Is(err, os.ErrNotExist) && want == "":
		return nil, nil
	case errors.Is(err, os.ErrNotExist):
		return nil, errors.New("the approved change that prepare put in doesn't reach finalize, so nothing is pushed")
	case err != nil:
		return nil, err
	case want == "":
		return nil, errors.New("prepare gave no SHA-256 of the approved change that it put in, so nothing is pushed")
	}
	data, err := open(getenv, approvedFile)
	if err != nil {
		return nil, err
	}
	if got := approvedchange.Sum(data); got != want {
		return nil, fmt.Errorf("the approved change that reaches finalize has the SHA-256 %s, not the %s that prepare gave, so nothing is pushed", got, want)
	}
	h, err := approvedchange.Parse(data)
	return &h, err
}

// putApproved puts the approved change h into the files of the commit on main that prepare put it in, with PUT_CHANGE, and
// leaves all of dialekt/ as that gives it in the index of COMMIT_DIR, over what the patch left there. The README.md files are
// the patch's, and for the step implement, whose commit is on main, the change's where the patch left them alone. It gives
// the paths that the index changes from the step's commit.
func putApproved(getenv func(string) string, h approvedchange.Handed, patched []string) ([]string, error) {
	checkout := getenv("COMMIT_DIR")
	repo, task := getenv("REPOSITORY"), getenv("ISSUE")
	// A HEAD that can't be read is no commit that h names.
	head, _ := exec.Command("git", "-C", checkout, "rev-parse", "HEAD").Output()
	if getenv("STEP") == definition.Implement && strings.TrimSpace(string(head)) != h.Commit {
		return nil, fmt.Errorf("the approved change was put into %s, and the step's commit is %q, so nothing is pushed", h.Commit, strings.TrimSpace(string(head)))
	}
	if err := approvedchange.Fetch(checkout, getenv("GITHUB_SERVER_URL")+"/"+repo, h.Commit); err != nil {
		return nil, fmt.Errorf("getting the commit on main that the approved change goes into: %w", err)
	}
	dir, err := os.MkdirTemp("", "put-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	tree, file := filepath.Join(dir, "tree"), filepath.Join(dir, "change.md")
	err = errors.Join(os.Mkdir(tree, 0o755), os.WriteFile(file, []byte(h.Change), 0o600))
	if err == nil {
		err = approvedchange.Extract(checkout, h.Commit, tree)
	}
	before, beforeErr := approvedchange.Files(tree)
	if err == nil {
		err = approvedchange.Put(getenv("PUT_CHANGE"), tree, task, file)
	}
	after, afterErr := approvedchange.Files(tree)
	if err = errors.Join(err, beforeErr, afterErr); err != nil {
		return nil, fmt.Errorf("the approved change of %s#%s can't be put in the specifications, so nothing is pushed: %w", repo, task, err)
	}
	keep := approvedchange.NotREADME
	if getenv("STEP") == definition.Implement {
		// A README.md of the change counts, unless the agent's patch changed it.
		keep = func(p string) bool {
			return approvedchange.NotREADME(p) || (!slices.Contains(patched, p) && !sameFile(before, after, p))
		}
	}
	indexed, indexedErr := result.Indexed(checkout, approvedchange.Folder)
	var gone []string
	for _, p := range indexed {
		if _, ok := after[p]; !ok && keep(p) {
			gone = append(gone, p)
		}
	}
	var put []result.Entry
	for p, f := range after {
		if keep(p) {
			put = append(put, result.Entry{Path: p, Data: f.Data, Executable: f.Executable})
		}
	}
	restaged := result.Restage(checkout, put, gone)
	staged, stagedErr := result.Staged(checkout)
	return staged, errors.Join(indexedErr, restaged, stagedErr)
}

// sameFile says whether p is the same in a and b, or is in neither.
func sameFile(a, b map[string]approvedchange.File, p string) bool {
	f, ok := a[p]
	g, okB := b[p]
	return ok == okB && f.Executable == g.Executable && string(f.Data) == string(g.Data)
}
