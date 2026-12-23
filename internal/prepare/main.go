package prepare

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tunnel49/loom/internal/envelope"
)

// Main runs the job from loom, a checkout of loom's main, and gives its exit code. It packs the
// commit in COMMIT_DIR for step STEP and leaves the files to upload, encrypted, in UPLOAD_DIR: beside
// Run's, issue.md, the work package of the issue the step works on, empty when it works on none.
// Its messages go to out.
func Main(loom string, getenv func(string) string, out io.Writer) int {
	if err := seal(loom, getenv, out); err != nil {
		fmt.Fprintf(out, "::error::%v\n", err)
		return 1
	}
	return 0
}

// seal packs the files in a temporary folder, so that the upload folder never holds plaintext, and
// writes there only once every file is encrypted.
func seal(loom string, getenv func(string) string, out io.Writer) error {
	kms, err := envelope.FromSettings(getenv)
	if err != nil {
		return err
	}
	plain, err := os.MkdirTemp("", "prepare-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(plain)
	packed, err := Run(loom, getenv("STEP"), getenv("COMMIT_DIR"), plain)
	if err != nil {
		return err
	}
	title, issue, err := readIssue(getenv, out)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(plain, "issue.md"), []byte(issue), 0o600); err != nil {
		return err
	}
	sealed := map[string][]byte{}
	for _, name := range []string{"definition.yaml", "issue.md", "workspace.tar"} {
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
	_, err = outputs.WriteString(set)
	return errors.Join(err, outputs.Close())
}
