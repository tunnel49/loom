package prepare

import (
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"strings"

	"github.com/tunnel49/loom/internal/definition"
	"go.yaml.in/yaml/v3"
)

// changeNamed gives the name of the OpenSpec change that an issue's text names, on the first line under the
// heading ## Change, and whether there is such a heading.
func changeNamed(text string) (string, bool) {
	under := false
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if under && line != "" {
			if strings.HasPrefix(line, "#") {
				break
			}
			return strings.Trim(line, "`"), true
		}
		under = under || line == "## Change"
	}
	return "", under
}

// readChange gives what an agent is told of an OpenSpec change in commit, the checkout of a commit: its
// proposal, specs and task list, word for word, each after its path.
func readChange(commit, step, name string) (string, error) {
	// A link in the commit can't lead out of a Root.
	root, err := os.OpenRoot(commit)
	if err != nil {
		return "", err
	}
	defer root.Close()
	dir := changeDir(root, step, name)
	specs, err := specsOf(root, dir)
	if err != nil {
		return "", err
	}
	files := append([]string{dir + "/proposal.md"}, specs...)
	told := ""
	for _, file := range append(files, dir+"/tasks.md") {
		data, err := root.ReadFile(file)
		if err != nil {
			return "", err
		}
		told += fmt.Sprintf("\n%s\n\n%s\n", file, strings.TrimSpace(string(data)))
	}
	return told, nil
}

// changeDir gives the folder of the change name in root, the checkout of a commit. It is the one beside the
// archive when there is one. Else, for any step but implement, it is the latest in the archive, whose folder is
// <date>-<name> with the date as 2026-12-23. When there is none, it is the one beside the archive, which the
// caller finds missing.
func changeDir(root *os.Root, step, name string) string {
	dir := "openspec/changes/" + name
	if info, err := root.Stat(dir); err == nil && info.IsDir() {
		return dir
	}
	if step == definition.Implement {
		return dir
	}
	entries, err := fs.ReadDir(root.FS(), "openspec/changes/archive")
	if err != nil {
		return dir
	}
	archived := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-` + regexp.QuoteMeta(name) + `$`)
	latest := ""
	for _, e := range entries {
		if e.IsDir() && archived.MatchString(e.Name()) && e.Name() > latest {
			latest = e.Name()
		}
	}
	if latest == "" {
		return dir
	}
	return "openspec/changes/archive/" + latest
}

// specsOf gives the paths of the specs of the change in dir in root, the checkout of a commit.
func specsOf(root *os.Root, dir string) ([]string, error) {
	return fs.Glob(root.FS(), dir+"/specs/*/spec.md")
}

// openSpecs adds the specs of the change name in commit to the readable files of the definition data, so that
// the agent finds them in its workspace, and gives the definition. Its task list is added to the writable files, when
// the step's policy allows it. The rest of it stays as it is.
func openSpecs(data []byte, commit, step, name string) ([]byte, error) {
	d, err := definition.Parse(data)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(commit)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	dir := changeDir(root, step, name)
	specs, err := specsOf(root, dir)
	if err != nil {
		return nil, err
	}
	for _, spec := range specs {
		d.Permissions.Readable = append(d.Permissions.Readable, "/"+spec)
	}
	tasks := dir + "/tasks.md"
	if d.Allowed(tasks) {
		if _, err := root.Stat(tasks); err != nil {
			return nil, err
		}
		d.Permissions.Writable = append(d.Permissions.Writable, "/"+tasks)
	}
	return yaml.Marshal(d)
}
