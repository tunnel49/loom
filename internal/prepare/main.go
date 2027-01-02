package prepare

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/github"
)

// Main runs the job from loom, a checkout of loom's main, and gives its exit code. It packs the
// commit in COMMIT_DIR for step STEP and leaves the files to upload, encrypted, in UPLOAD_DIR: beside
// Run's, issue.md, what the agent is told of the issue the step works on, empty when it works on none, and
// reason.md, the reason that the pull request gives (reasonOf), only when there is one, and for a step whose result is an
// answer read-to.md, the address of the newest comment that the agent is told, empty when there is none.
// For the step fix, issue.md ends with what people wrote on the pull request it works on (fix.go). Its messages go to out.
func Main(loom string, getenv func(string) string, out io.Writer) int {
	if err := seal(loom, getenv, out); err != nil {
		fmt.Fprintf(out, "::error::%s\n", annotation.Replace(err.Error()))
		return 1
	}
	return 0
}

// ApprovedChange is the file that holds what finalize puts in again (put.go); it is sealed as ApprovedChange + ".sealed".
const ApprovedChange = "approved-change"

// annotation escapes text as GitHub reads it in a workflow command, so that all its lines are on the run page.
var annotation = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")

// seal packs the files in a temporary folder, so that the upload folder never holds plaintext, and
// writes there only once every file is encrypted.
func seal(loom string, getenv func(string) string, out io.Writer) error { //nolint:gocognit // older than the limit
	if needed := getenv("SIGNATURE_NEEDED"); needed != "true" && needed != "false" {
		return fmt.Errorf("prepare: SIGNATURE_NEEDED is %q, and should say with true or false whether the step needs a signed copy of its Task", needed)
	}
	kms, err := envelope.FromSettings(getenv)
	if err != nil {
		return err
	}
	plain, err := os.MkdirTemp("", "prepare-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(plain)
	var fixed github.PullRequest
	if getenv("STEP") == definition.Fix {
		if fixed, _, err = fixedPullRequest(getenv); err != nil {
			return err
		}
	}
	packed, err := Run(loom, getenv("STEP"), getenv("COMMIT_DIR"), plain, getenv("GOPROXY"), getenv)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(plain, "definition.yaml"))
	if err != nil {
		return err
	}
	asked, err := definition.Parse(data)
	if err != nil {
		return err
	}
	title, issue, change, readTo, err := readIssue(getenv, out, asked.Discussion, asked.SubIssues, packed.Placed)
	if err != nil {
		return err
	}
	if getenv("STEP") == definition.Fix {
		said, err := readPullRequest(getenv, out, fixed, packed.Placed.Stale)
		if err != nil {
			return err
		}
		issue += said
	}
	// A reviewer of a commit that was built is told the result of its tests, after the instructions and before the Change or issue.
	told := issue
	if asked.Result == definition.Findings && !packed.OnMain {
		told = testsTold(getenv("COMMIT_DIR"), out) + issue
	}
	if err := os.WriteFile(filepath.Join(plain, "issue.md"), []byte(told), 0o600); err != nil {
		return err
	}
	names := []string{"definition.yaml", "issue.md", "object-format", "workspace.tar"}
	// The address of the newest comment the agent is told goes on to finalize, which the agent never touches.
	if asked.Result == definition.Answer {
		if err := os.WriteFile(filepath.Join(plain, "read-to.md"), []byte(readTo), 0o600); err != nil {
			return err
		}
		names = append(names, "read-to.md")
	}
	if change != "" {
		if getenv("STEP") == definition.Implement {
			if err := checkUpToDate(getenv, getenv("COMMIT_DIR"), change); err != nil {
				return err
			}
		}
		// The agent finds the specs of the change it builds, to read. Finalize reads the definition from main.
		def := filepath.Join(plain, "definition.yaml")
		data, err := os.ReadFile(def)
		if err != nil {
			return err
		}
		if data, err = openSpecs(data, getenv("COMMIT_DIR"), getenv("STEP"), change); err != nil {
			return err
		}
		if err := os.WriteFile(def, data, 0o644); err != nil {
			return err
		}
		reason, err := readReason(getenv("COMMIT_DIR"), getenv("STEP"), change)
		if err != nil {
			return fmt.Errorf("prepare: %s#%s names the change %s: %w", getenv("REPOSITORY"), getenv("ISSUE"), change, err)
		}
		// Finalize archives the change that the step builds.
		if getenv("STEP") != definition.Propose {
			if err := os.WriteFile(filepath.Join(plain, "change.md"), []byte(change), 0o600); err != nil {
				return err
			}
			names = append(names, "change.md")
		}
		if reason != "" {
			if err := os.WriteFile(filepath.Join(plain, "reason.md"), []byte(reason), 0o600); err != nil {
				return err
			}
			names = append(names, "reason.md")
		}
	}
	// What finalize puts in again goes on as it is. The agent never touches it.
	if packed.Placed.Handed != nil {
		// A file that can't be written fails the loop below, which reads it.
		_ = os.WriteFile(filepath.Join(plain, ApprovedChange), packed.Placed.Handed, 0o600)
		names = append(names, ApprovedChange)
	}
	sealed := map[string][]byte{}
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(plain, name))
		if err != nil {
			return err
		}
		if sealed[name+".sealed"], err = envelope.Seal(context.Background(), kms, data); err != nil {
			return fmt.Errorf("prepare: encrypting %s: %w", name, err)
		}
	}
	for name, data := range sealed {
		if err := os.WriteFile(filepath.Join(getenv("UPLOAD_DIR"), name), data, 0o644); err != nil {
			return err
		}
	}
	outputs, err := os.OpenFile(getenv("GITHUB_OUTPUT"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	set := "workspace-sha256=" + packed.SHA256 + "\n"
	if issue != "" {
		set += "issue-title=" + title + "\n"
	}
	if packed.Placed.Handed != nil {
		set += "approved-change=" + packed.Placed.HandedSum + "\n"
	}
	_, err = outputs.WriteString(set)
	return errors.Join(err, outputs.Close())
}
