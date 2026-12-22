package prepare_test

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare"
)

const stepsFile = "instructions: Write it.\npermissions:\n  readable: [\"/internal/\"]\n"

// job is what a run of the prepare job left behind.
type job struct {
	code    int
	log     string
	outputs string            // the job outputs it set
	upload  map[string][]byte // the files in the folder that is uploaded
}

// run runs the prepare job for step "s", which definition defines, and a commit with one file,
// internal/run.go.
func run(t *testing.T, kms envelope.CloudKMS, definition string) job {
	t.Helper()
	loom := tree(t, map[string]string{
		"config/sandbox/s.yaml":       definition,
		"config/sandbox/artifact-key": envelopetest.Key + "\n",
	})
	commit := tree(t, map[string]string{"internal/run.go": "package run\n"})
	upload, temp := t.TempDir(), t.TempDir()
	outputs := filepath.Join(t.TempDir(), "outputs")
	t.Setenv("TMPDIR", temp)
	env := map[string]string{
		"STEP": "s", "COMMIT_DIR": commit, "UPLOAD_DIR": upload, "GOOGLE_TOKEN": kms.Token,
		"CLOUDKMS_API_URL": kms.URL, "GITHUB_OUTPUT": outputs,
	}
	var log bytes.Buffer
	j := job{upload: map[string][]byte{}}
	j.code = prepare.Main(loom, func(name string) string { return env[name] }, &log)
	j.log = log.String()
	set, err := os.ReadFile(outputs)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	j.outputs = string(set)
	files, err := os.ReadDir(upload)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if j.upload[f.Name()], err = os.ReadFile(filepath.Join(upload, f.Name())); err != nil {
			t.Fatal(err)
		}
	}
	if left, err := os.ReadDir(temp); err != nil || len(left) > 0 {
		t.Errorf("the job left %v in its temporary folder, %v", left, err)
	}
	return j
}

// Scenario: A step's commit (spec step-artifacts).
func TestAStepsCommit(t *testing.T) {
	kms := envelopetest.CloudKMS(t, "", 0)
	j := run(t, kms, stepsFile)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	open := func(name string) []byte {
		t.Helper()
		plain, err := envelope.Open(context.Background(), kms, j.upload[name])
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return plain
	}
	if got := string(open("definition.yaml.sealed")); got != stepsFile {
		t.Errorf("definition = %q, want main's %q", got, stepsFile)
	}
	packed := open("workspace.tar.sealed")
	r := tar.NewReader(bytes.NewReader(packed))
	h, err := r.Next()
	if err != nil {
		t.Fatal(err)
	}
	content, err := io.ReadAll(r)
	if err != nil || h.Name != "internal/run.go" || string(content) != "package run\n" {
		t.Errorf("workspace holds %s %q, %v; want the commit's internal/run.go", h.Name, content, err)
	}
	if want := fmt.Sprintf("workspace-sha256=%x\n", sha256.Sum256(packed)); j.outputs != want {
		t.Errorf("job outputs = %q, want %q", j.outputs, want)
	}
}

// Scenario: Downloading a run's artifacts (spec step-artifacts): no uploaded file holds any of what
// the job packed.
func TestDownloadingARunsArtifacts(t *testing.T) {
	j := run(t, envelopetest.CloudKMS(t, "", 0), stepsFile)
	if len(j.upload) != 2 {
		t.Errorf("%d files to upload, want 2", len(j.upload))
	}
	for name, data := range j.upload {
		for _, plain := range []string{"package run", "internal/run.go", "permissions", "readable", "Write it"} {
			if bytes.Contains(data, []byte(plain)) {
				t.Errorf("%s holds the plaintext %q", name, plain)
			}
		}
	}
}

// Scenario: A step without instructions (spec agent-sandbox).
func TestStepWithoutInstructions(t *testing.T) {
	for name, line := range map[string]string{"none": "", "blank": "instructions: \" \"\n"} {
		t.Run(name, func(t *testing.T) {
			j := run(t, envelopetest.CloudKMS(t, "", 0), line+"permissions:\n  readable: [\"/internal/\"]\n")
			if j.code == 0 {
				t.Error("the job succeeded")
			}
			if want := `::error::prepare: step "s": the definition has no instructions`; !strings.Contains(j.log, want) {
				t.Errorf("the log lacks the error %q:\n%s", want, j.log)
			}
			if len(j.upload) > 0 || j.outputs != "" {
				t.Errorf("%d files to upload, job outputs %q; want none", len(j.upload), j.outputs)
			}
		})
	}
}

// Scenario: Cloud KMS refuses (spec step-artifacts), from the first file or only after it.
func TestCloudKMSRefuses(t *testing.T) {
	const refusal = "Permission 'cloudkms.cryptoKeyVersions.useToEncrypt' denied on resource"
	for allowed := range int32(2) {
		j := run(t, envelopetest.CloudKMS(t, refusal, allowed), stepsFile)
		if j.code == 0 {
			t.Errorf("after %d files: the job succeeded", allowed)
		}
		if !strings.Contains(j.log, refusal) || strings.Contains(j.log, envelopetest.Token) {
			t.Errorf("after %d files: want Cloud KMS's message and no token in the log:\n%s", allowed, j.log)
		}
		if len(j.upload) > 0 || j.outputs != "" {
			t.Errorf("after %d files: %d files to upload, job outputs %q; want none", allowed, len(j.upload), j.outputs)
		}
	}
}

// Case 1.4 (spec step-artifacts, "A step's commit"): the key loom's main names is one key of Cloud
// KMS, and every step definition there is one prepare takes.
func TestKeyAndDefinitionsOnMain(t *testing.T) {
	loom := filepath.Join("..", "..")
	key, err := os.ReadFile(filepath.Join(loom, "config", "sandbox", "artifact-key"))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^projects/[^/\s]+/locations/[^/\s]+/keyRings/[^/\s]+/cryptoKeys/[^/\s]+\n$`).Match(key) {
		t.Errorf("config/sandbox/artifact-key = %q, want a Cloud KMS key's resource name", key)
	}
	steps, err := filepath.Glob(filepath.Join(loom, "config", "sandbox", "*.yaml"))
	if err != nil || len(steps) == 0 {
		t.Fatalf("no step definitions, %v", err)
	}
	for _, path := range steps {
		step := strings.TrimSuffix(filepath.Base(path), ".yaml")
		if _, err := prepare.Run(loom, step, t.TempDir(), t.TempDir()); err != nil {
			t.Error(err)
		}
	}
}
