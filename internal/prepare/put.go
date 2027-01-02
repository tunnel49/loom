package prepare

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/loom/internal/approvedchange"
	"github.com/tunnel49/loom/internal/definition"
)

// Placed says what became of the approved change of a Task's signed copy (spec approved-change).
type Placed struct {
	// In says that the change is in the checkout's specifications, for the agent to find.
	In bool
	// Stale says that the commit of a pull request didn't have the change as it was approved last.
	Stale bool
	// Handed is what goes on to finalize, and its SHA-256 in hex. Both are empty for a step that hands back no patch.
	Handed    []byte
	HandedSum string
}

// putsChange says whether the step's agent is to find the approved change of the signed copy in place: the steps implement and
// fix, and a step that reviews, for a Task whose copy has a change.
func putsChange(step string, d definition.Definition, getenv func(string) string) bool {
	if getenv == nil || getenv("SIGNATURE_NEEDED") != "true" || getenv("ISSUE") == "" || getenv("SIGNED_CHANGE") == "" {
		return false
	}
	return step == definition.Implement || step == definition.Fix || d.Result == definition.Findings
}

// putChange (out is a folder of its own to work in) puts the approved change that SIGNED_CHANGE names into the files of commit, a checkout: in place when the step is
// implement, whose commit is on main. For a pull request it puts the change into the files of base, the commit where the pull
// request left main, and gives commit those files in dialekt/, but for its README.md files. A step that reviews a commit on
// main gets nothing put in.
func putChange(step string, d definition.Definition, commit, out, base string, onMain bool, getenv func(string) string) (Placed, error) {
	if onMain && d.Result == definition.Findings {
		return Placed{}, nil
	}
	repo, task := getenv("REPOSITORY"), getenv("ISSUE")
	text, err := os.ReadFile(getenv("SIGNED_CHANGE"))
	if err != nil {
		return Placed{}, fmt.Errorf("prepare: the signed copy of %s#%s is missing or can't be read: %w", repo, task, err)
	}
	refused := func(err error) error {
		return fmt.Errorf("prepare: the approved change of %s#%s can't be put in the specifications: %w", repo, task, err)
	}
	placed := Placed{In: true}
	if step == definition.Implement {
		head, err := git(commit, "rev-parse", "HEAD")
		if err != nil {
			return Placed{}, fmt.Errorf("prepare: reading the commit's ID: %w", err)
		}
		base = strings.TrimSpace(head)
		if err := approvedchange.Put(getenv("PUT_CHANGE"), commit, task, getenv("SIGNED_CHANGE")); err != nil {
			return Placed{}, refused(err)
		}
	} else {
		// What goes wrong before the files are put in is the error of the whole; none of the later steps runs after it.
		tree := filepath.Join(out, "put-tree")
		defer os.RemoveAll(tree)
		err = os.Mkdir(tree, 0o755)
		if err == nil {
			err = approvedchange.Extract(commit, base, tree)
		}
		if err == nil {
			err = approvedchange.Put(getenv("PUT_CHANGE"), tree, task, getenv("SIGNED_CHANGE"))
		}
		want, wantErr := approvedchange.Files(tree)
		have, haveErr := approvedchange.Files(commit)
		if err = errors.Join(err, wantErr, haveErr); err == nil {
			placed.Stale = !approvedchange.Same(have, want, approvedchange.NotREADME)
			err = approvedchange.Replace(commit, want, approvedchange.NotREADME)
		}
		if err != nil {
			return Placed{}, refused(err)
		}
	}
	if d.Result == "" {
		handed, sum := approvedchange.Handed{Commit: base, Change: string(text)}.Marshal()
		placed.Handed, placed.HandedSum = handed, sum
	}
	return placed, nil
}
