// Package signedtask gets the copy of a Task that somebody approved. The workflow approve-task.yaml signs such
// copies and files each under the Task's address, in the Task's own repository.
package signedtask

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	copyType = "https://github.com/tunnel49/loom/task-approval/v1"
	signer   = "https://github.com/tunnel49/loom/.github/workflows/approve-task.yaml@refs/heads/main"
)

// approval is what approve-task.yaml signs. It has more fields, which nothing here needs.
type approval struct {
	Task, Title, Text, ApprovedBy, Role, Comment string
	ApprovedAt                                   time.Time
	Change                                       *struct{ Text string } // nil when the Task had no artifact `Change`
}

// counts is the one rule on whose approval counts.
func (a approval) counts() bool { return a.Role == "admin" || a.Role == "maintain" }

var (
	repository = regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9._-]+$`)
	number     = regexp.MustCompile(`^[1-9][0-9]*$`)
)

// Main writes the approved text of the Task REPOSITORY#NUMBER to a new file in RUNNER_TEMP, and its change to another
// one if it has one. It gives GITHUB_OUTPUT their paths and the title. gh reads GH_TOKEN. The Task itself is never read, since it may have been edited.
func Main(getenv func(string) string, out io.Writer) int {
	if err := run(getenv, out); err != nil {
		fmt.Fprintf(out, "::error::%s\n", annotation.Replace(err.Error()))
		return 1
	}
	return 0
}

var annotation = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")

func run(getenv func(string) string, out io.Writer) error {
	repo, issue := getenv("REPOSITORY"), getenv("NUMBER")
	if !repository.MatchString(repo) || !number.MatchString(issue) {
		return fmt.Errorf("%q and %q aren't a repository and a Task's number", repo, issue)
	}
	task := repo + "#" + issue
	dir, err := os.MkdirTemp(getenv("RUNNER_TEMP"), "signed-task-")
	address := filepath.Join(dir, "address")
	if err == nil {
		err = os.WriteFile(address, []byte(task), 0o644)
	}
	if err != nil {
		return err
	}
	a, err := newest(address, repo, task)
	if err != nil {
		return err
	}
	if strings.ContainsAny(a.Title, "\r\n") {
		return errors.New("the title has more than one line")
	}
	file := filepath.Join(dir, "task.md")
	written := os.WriteFile(file, []byte(a.Text), 0o644)
	change := ""
	if a.Change != nil {
		change = filepath.Join(dir, "change.md")
		written = errors.Join(written, os.WriteFile(change, []byte(a.Change.Text), 0o644))
	}
	fmt.Fprintf(out, "%s was approved by %s (%s) at %s: %s\n",
		a.Task, a.ApprovedBy, a.Role, a.ApprovedAt.Format(time.RFC3339), a.Comment)
	outputs, err := os.OpenFile(getenv("GITHUB_OUTPUT"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return errors.Join(written, err)
	}
	_, err = fmt.Fprintf(outputs, "file=%s\nchange=%s\ntitle=%s\n", file, change, a.Title)
	return errors.Join(written, err, outputs.Close())
}

// newest gives the newest copy whose approval counts. `address` is a file with the Task's address in it, which gh
// takes for what was signed.
func newest(address, repo, task string) (approval, error) {
	// `gh attestation verify` says the same for a Task without a copy as for a copy that it refuses, so this comes first.
	digest := fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(task)))
	if _, err := gh("api", "repos/"+repo+"/attestations/"+digest); err != nil {
		if strings.Contains(err.Error(), "HTTP 404") {
			return approval{}, fmt.Errorf("%s isn't signed: nobody has approved it yet", task)
		}
		return approval{}, fmt.Errorf("asking GitHub for the signed copies of %s: %w", task, err)
	}

	// The limit is the highest that gh takes. By default it looks at 30.
	verified, err := gh("attestation", "verify", address, "--repo", repo, "--predicate-type", copyType,
		"--cert-identity", signer, "--limit", "1000", "--format", "json")
	if err != nil {
		return approval{}, fmt.Errorf("checking who signed the copies of %s: %w", task, err)
	}
	var copies []struct {
		VerificationResult struct{ Statement struct{ Predicate approval } }
	}
	if err := json.Unmarshal(verified, &copies); err != nil {
		return approval{}, fmt.Errorf("reading the signed copies of %s: %w", task, err)
	}
	var found approval
	for _, c := range copies {
		if a := c.VerificationResult.Statement.Predicate; a.Task == task && a.counts() && a.ApprovedAt.After(found.ApprovedAt) {
			found = a
		}
	}
	if found.Task == "" {
		return approval{}, fmt.Errorf("%s is signed, but nobody whose approval counts has approved it: that takes an admin or a maintainer", task)
	}
	return found, nil
}

// gh gives gh's output, or an error with its own message.
func gh(args ...string) ([]byte, error) {
	var stderr bytes.Buffer
	cmd := exec.Command("gh", args...)
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gh %s: %w\n%s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return output, nil
}
