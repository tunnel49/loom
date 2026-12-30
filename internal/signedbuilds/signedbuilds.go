// Package signedbuilds says which Tasks the factory builds only with a signed approval (spec signed-builds). The action
// .github/actions/signed-task then gets the signed copy, or fails.
package signedbuilds

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/github"
)

// label is the label on a repository's catalogue that says that its Tasks need no signature, and allowed its value.
const (
	label   = "tunnel49.net/unsigned-tasks"
	allowed = "allowed"
)

// unsigned are the Steps, and the Flows of the same names, that work on what nobody has approved yet. They are named here, and
// not those that need a signature, so that a new Step needs one without anybody thinking of it. trial works on no Task.
var unsigned = []string{definition.Propose, definition.Record, definition.Discuss, "split", "trial"}

// name is what a repository's name looks like on GitHub.
var name = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

var annotation = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")

// Main writes needed=true or needed=false to GITHUB_OUTPUT: whether WORK, a Step or a Flow, needs the signed copy of a Task in
// REPOSITORY, a name in tunnel49. It reads the repository's catalog-info.yaml on main with GH_TOKEN, and says on the run's page
// why a signature is needed. It fails only when it can't write its output.
func Main(getenv func(string) string, out io.Writer) int {
	needed, reason, warn := Needed(getenv, getenv("WORK"), getenv("REPOSITORY"))
	if reason != "" {
		level := "notice"
		if warn {
			level = "warning"
		}
		fmt.Fprintf(out, "::%s::%s\n", level, annotation.Replace(reason))
	}
	if err := output(getenv("GITHUB_OUTPUT"), fmt.Sprintf("needed=%t\n", needed)); err != nil {
		fmt.Fprintf(out, "::error::%s\n", annotation.Replace(err.Error()))
		return 1
	}
	return 0
}

// Needed says whether the Step or Flow work needs the signed copy of a Task in repository, and if so why. warn is true when
// the reason is that the catalogue couldn't be read. No catalogue is read for a work that needs no signature.
func Needed(getenv func(string) string, work, repository string) (needed bool, reason string, warn bool) {
	if slices.Contains(unsigned, work) {
		return false, "", false
	}
	prefix := fmt.Sprintf("Tasks in tunnel49/%s need a signed approval: ", repository)
	if !name.MatchString(repository) || repository == "." || repository == ".." {
		return true, prefix + "its catalog-info.yaml on main couldn't be read: it isn't a repository's name", true
	}
	data, err := fetch(getenv, repository)
	if err != nil {
		if strings.HasPrefix(err.Error(), "GitHub answered 404 ") {
			return true, prefix + "it has no catalog-info.yaml on main", false
		}
		return true, prefix + "its catalog-info.yaml on main couldn't be read: " + err.Error(), true
	}
	var entity struct {
		Kind     string `yaml:"kind"`
		Metadata struct {
			Name   string            `yaml:"name"`
			Labels map[string]string `yaml:"labels"`
		} `yaml:"metadata"`
	}
	if err := yaml.Unmarshal(data, &entity); err != nil {
		return true, prefix + "its catalog-info.yaml on main couldn't be read: " + err.Error(), true
	}
	if entity.Kind != "Location" || entity.Metadata.Name != repository {
		return true, prefix + fmt.Sprintf("its catalog-info.yaml on main isn't a Location named %s", repository), false
	}
	value, ok := entity.Metadata.Labels[label]
	switch {
	case !ok:
		return true, prefix + "its catalog-info.yaml on main has no label " + label, false
	case value != allowed:
		return true, prefix + fmt.Sprintf("the label %s in its catalog-info.yaml on main is %q and not %q", label, value, allowed), false
	}
	return false, "", false
}

// fetch gives catalog-info.yaml in the root of main of tunnel49/repository.
func fetch(getenv func(string) string, repository string) ([]byte, error) {
	var file struct {
		Type     string `json:"type"`
		Encoding string `json:"encoding"`
		Content  string `json:"content"`
	}
	if err := github.Call(getenv, "GET", "/repos/tunnel49/"+repository+"/contents/catalog-info.yaml?ref=main", nil, &file); err != nil {
		return nil, err
	}
	if file.Type != "file" || file.Encoding != "base64" {
		return nil, errors.New("GitHub didn't give a file")
	}
	return base64.StdEncoding.DecodeString(strings.ReplaceAll(file.Content, "\n", ""))
}

func output(path, line string) error {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = file.WriteString(line)
	return errors.Join(err, file.Close())
}
