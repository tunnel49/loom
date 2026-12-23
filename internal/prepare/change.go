package prepare

import (
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"strings"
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

// changeName is how OpenSpec names a change. The archive's have the date in front, and are in a folder of their own.
var changeName = regexp.MustCompile("^[a-z][a-z0-9]*(-[a-z0-9]+)*$")

// readChange gives what an agent is told of an OpenSpec change in commit, the checkout of a commit: its
// proposal, specs and task list, word for word, each after its path.
func readChange(commit, name string) (string, error) {
	// A link in the commit can't lead out of a Root.
	root, err := os.OpenRoot(commit)
	if err != nil {
		return "", err
	}
	defer root.Close()
	dir := "openspec/changes/" + name
	specs, err := fs.Glob(root.FS(), dir+"/specs/*/spec.md")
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
