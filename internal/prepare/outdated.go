package prepare

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/github"
)

// requirementHeading starts the text of a requirement in a spec.
const requirementHeading = "### Requirement:"

// touched is a requirement that a change modifies, removes or renames, in a spec.
type touched struct{ spec, requirement string }

// touchedBy gives the requirements that the delta spec text modifies, removes or renames, the renamed by their
// old name. The ones it adds are left out: there is no older text of them to differ from.
func touchedBy(spec, text string) []touched {
	var found []touched
	section := ""
	var fence fence
	for line := range strings.Lines(text) {
		if fence.holds(line) {
			continue
		}
		line = strings.TrimRight(line, " \r\n")
		switch {
		case strings.HasPrefix(line, "## "):
			section, _, _ = strings.Cut(strings.TrimPrefix(line, "## "), " ")
		case section == "MODIFIED" || section == "REMOVED":
			if name, ok := strings.CutPrefix(line, requirementHeading); ok {
				found = append(found, touched{spec, strings.TrimSpace(name)})
			}
		case section == "RENAMED":
			if from, ok := strings.CutPrefix(line, "- FROM:"); ok {
				from = strings.Trim(strings.TrimSpace(from), "`")
				if name, ok := strings.CutPrefix(from, requirementHeading); ok {
					found = append(found, touched{spec, strings.TrimSpace(name)})
				}
			}
		}
	}
	return found
}

// fence is the fenced block that a reader of Markdown is in: its opening backticks or tildes, empty outside one.
type fence string

// holds reads the next line, and gives whether it belongs to a fenced block. What looks like a heading there is an example.
func (f *fence) holds(line string) bool {
	line = strings.TrimSpace(line)
	mark := line
	for _, c := range []string{"`", "~"} {
		if strings.HasPrefix(line, c) {
			mark = line[:len(line)-len(strings.TrimLeft(line, c))]
		}
	}
	marks := strings.HasPrefix(mark, "```") || strings.HasPrefix(mark, "~~~")
	switch {
	case *f == "" && marks:
		*f = fence(mark)
	case *f == "":
		return false
	case marks && line == mark && strings.HasPrefix(mark, string(*f)):
		*f = ""
	}
	return true
}

// requirementIn gives the text of the requirement name in a spec, up to the next heading of its level or above,
// with its spaces and line breaks made into single spaces, and whether the spec has it.
func requirementIn(spec, name string) (string, bool) {
	var words []string
	in, found := false, false
	var fence fence
	for line := range strings.Lines(spec) {
		if !fence.holds(line) {
			if in && (strings.HasPrefix(line, "### ") || strings.HasPrefix(line, "## ")) {
				break
			}
			if n, ok := strings.CutPrefix(line, requirementHeading); ok && strings.TrimSpace(n) == name {
				in, found = true, true
			}
		}
		if in {
			words = append(words, strings.Fields(line)...)
		}
	}
	return strings.Join(words, " "), found
}

// checkUpToDate stops the step implement when a requirement that the change in commit, the checkout of a commit,
// modifies, removes or renames has another text there than in the commit that last edited the change. It asks GitHub's
// API for that commit and for the spec as it was then, since the checkout has no history.
func checkUpToDate(getenv func(string) string, commit, change string) error {
	root, err := os.OpenRoot(commit)
	if err != nil {
		return err
	}
	defer root.Close()
	dir := changeDir(root, definition.Implement, change)
	specs, err := specsOf(root, dir)
	if err != nil {
		return err
	}
	var all []touched
	for _, path := range specs {
		data, err := root.ReadFile(path)
		if err != nil {
			return err
		}
		spec := strings.TrimSuffix(strings.TrimPrefix(path, dir+"/specs/"), "/spec.md")
		all = append(all, touchedBy(spec, string(data))...)
	}
	if len(all) == 0 {
		return nil
	}
	var refusal bytes.Buffer
	cmd := exec.Command("git", "-C", commit, "rev-parse", "HEAD")
	cmd.Stderr = &refusal
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("prepare: reading the commit's ID: git rev-parse: %w\n%s", err, bytes.TrimSpace(refusal.Bytes()))
	}
	head, repo := strings.TrimSpace(string(out)), getenv("REPOSITORY")
	var edits []struct{ SHA string }
	err = github.Call(getenv, http.MethodGet, fmt.Sprintf("/repos/%s/commits?path=%s&sha=%s&per_page=1",
		repo, url.QueryEscape(dir), url.QueryEscape(head)), nil, &edits)
	if err != nil {
		return fmt.Errorf("prepare: reading the commit that last edited the change %s: %w", change, err)
	}
	if len(edits) == 0 {
		return fmt.Errorf("prepare: GitHub knows no commit that edited the change %s before %s", change, head)
	}
	edited := edits[0].SHA
	then := map[string]*string{} // the spec as it was when the change was last edited; nil: it wasn't there
	var outdated []string
	for _, r := range all {
		old, ok := then[r.spec]
		if !ok {
			if old, err = specAt(getenv, repo, r.spec, edited); err != nil {
				return fmt.Errorf("prepare: reading spec %s as it was in %s, when the change %s was last edited: %w", r.spec, edited, change, err)
			}
			then[r.spec] = old
		}
		if old == nil {
			continue
		}
		before, ok := requirementIn(*old, r.requirement)
		if !ok {
			continue
		}
		now := ""
		if data, err := root.ReadFile("openspec/specs/" + r.spec + "/spec.md"); err == nil {
			now, _ = requirementIn(string(data), r.requirement)
		} else if !os.IsNotExist(err) {
			return err
		}
		if now != before {
			outdated = append(outdated, fmt.Sprintf("%q in spec %s", r.requirement, r.spec))
		}
	}
	if len(outdated) > 0 {
		return fmt.Errorf("prepare: the change %s is outdated: its requirement %s has another text in %s than in https://github.com/%s/commit/%s, which last edited the change; bring the change up to date first",
			change, strings.Join(outdated, ", "), head, repo, edited)
	}
	return nil
}

// specAt gives the spec of repo as it was in commit, nil when it wasn't there.
func specAt(getenv func(string) string, repo, spec, commit string) (*string, error) {
	var file struct{ Content string }
	err := github.Call(getenv, http.MethodGet, fmt.Sprintf("/repos/%s/contents/openspec/specs/%s/spec.md?ref=%s",
		repo, url.PathEscape(spec), url.QueryEscape(commit)), nil, &file)
	if err != nil {
		if strings.HasPrefix(err.Error(), "GitHub answered 404") {
			return nil, nil
		}
		return nil, err
	}
	data, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(file.Content, "\n", ""))
	if err != nil {
		return nil, err
	}
	text := string(data)
	return &text, nil
}
