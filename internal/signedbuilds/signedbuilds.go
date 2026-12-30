// Package signedbuilds says which Tasks the factory builds only with a signed approval (spec signed-builds). The action
// .github/actions/signed-task then gets the signed copy, or fails.
package signedbuilds

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/tunnel49/loom/internal/definition"
)

// listFile is the list in loom's config of the repositories that are built without a signature.
const listFile = "unsigned-repositories.yaml"

// unsigned are the Steps, and the Flows of the same names, that work on what nobody has approved yet. They are named here, and
// not those that need a signature, so that a new Step needs one without anybody thinking of it. trial works on no Task.
var unsigned = []string{definition.Propose, definition.Record, definition.Discuss, "split", "trial"}

// name is what a repository's name looks like on GitHub.
var name = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

var annotation = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")

// Main writes needed=true or needed=false to GITHUB_OUTPUT: whether WORK, a Step or a Flow, needs the signed copy of a Task in
// REPOSITORY, a name in tunnel49. It reads the list in loom, a checkout of loom's main, and gives the job's exit code.
func Main(loom string, getenv func(string) string, out io.Writer) int {
	needed, err := Needed(loom, getenv("WORK"), getenv("REPOSITORY"))
	if err == nil {
		err = output(getenv("GITHUB_OUTPUT"), fmt.Sprintf("needed=%t\n", needed))
	}
	if err != nil {
		fmt.Fprintf(out, "::error::%s\n", annotation.Replace(err.Error()))
		return 1
	}
	return 0
}

// Needed says whether the Step or Flow work needs the signed copy of a Task in repository. It fails when the list has to be
// read for that and can't be used.
func Needed(loom, work, repository string) (bool, error) {
	if slices.Contains(unsigned, work) {
		return false, nil
	}
	list, err := read(loom)
	if err != nil {
		return false, fmt.Errorf("config/%s can't be used, so it isn't known whether the Task has to be signed: %w", listFile, err)
	}
	return !slices.Contains(list, repository), nil
}

func read(loom string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(loom, "config", listFile))
	if err != nil {
		return nil, err
	}
	var list struct {
		Repositories *[]yaml.Node `yaml:"repositories"`
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&list); err != nil {
		return nil, err
	}
	if list.Repositories == nil {
		return nil, errors.New("it has no list `repositories`")
	}
	var names []string
	for _, n := range *list.Repositories {
		if n.Tag != "!!str" || !name.MatchString(n.Value) {
			return nil, fmt.Errorf("line %d isn't a repository's name", n.Line)
		}
		names = append(names, n.Value)
	}
	return names, nil
}

func output(path, line string) error {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = file.WriteString(line)
	return errors.Join(err, file.Close())
}
