package prepare

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/loom/internal/envelope"
)

// Main runs the job from loom, a checkout of loom's main, and gives its exit code. It packs the
// commit in COMMIT_DIR for step STEP and leaves the files to upload, encrypted, in UPLOAD_DIR.
// Its messages go to out.
func Main(loom string, getenv func(string) string, out io.Writer) int {
	if err := seal(loom, getenv); err != nil {
		fmt.Fprintf(out, "::error::%v\n", err)
		return 1
	}
	return 0
}

// seal packs the files in a temporary folder, so that the upload folder never holds plaintext.
func seal(loom string, getenv func(string) string) error {
	key, err := os.ReadFile(filepath.Join(loom, "config", "sandbox", "artifact-key"))
	if err != nil {
		return err
	}
	kms := envelope.CloudKMS{
		Key:   strings.TrimSpace(string(key)),
		Token: getenv("GOOGLE_TOKEN"),
		URL:   getenv("CLOUDKMS_API_URL"),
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
	for _, name := range []string{"definition.yaml", "workspace.tar"} {
		data, err := os.ReadFile(filepath.Join(plain, name))
		if err != nil {
			return err
		}
		sealed, err := envelope.Seal(context.Background(), kms, data)
		if err != nil {
			return fmt.Errorf("prepare: encrypting %s: %w", name, err)
		}
		if err := os.WriteFile(filepath.Join(getenv("UPLOAD_DIR"), name+".sealed"), sealed, 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(getenv("GITHUB_OUTPUT"), []byte("workspace-sha256="+packed.SHA256+"\n"), 0o644)
}
