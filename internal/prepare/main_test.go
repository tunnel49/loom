package prepare_test

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/prepare"
)

const (
	keyName   = "projects/p/locations/l/keyRings/r/cryptoKeys/k"
	token     = "a-google-token"
	stepsFile = "permissions:\n  readable: [\"/internal/\"]\n"
)

// cloudKMS serves Cloud KMS's encrypt and decrypt for keyName and token, wrapping by XOR. With a
// refusal, it answers every call after the first allowed ones with it.
func cloudKMS(t *testing.T, refusal string, allowed int32) envelope.CloudKMS {
	t.Helper()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if refusal != "" && calls.Add(1) > allowed || r.Header.Get("Authorization") != "Bearer "+token {
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{
				"status": "PERMISSION_DENIED", "message": refusal}})
			return
		}
		from, to := "plaintext", "ciphertext"
		if strings.HasSuffix(r.URL.Path, ":decrypt") {
			from, to = to, from
		}
		var in map[string]string
		json.NewDecoder(r.Body).Decode(&in)
		data, err := base64.StdEncoding.DecodeString(in[from])
		if err != nil || !strings.HasPrefix(r.URL.Path, "/v1/"+keyName+":") {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		for i := range data {
			data[i] ^= 0x5a
		}
		json.NewEncoder(w).Encode(map[string]string{to: base64.StdEncoding.EncodeToString(data)})
	}))
	t.Cleanup(srv.Close)
	return envelope.CloudKMS{Key: keyName, Token: token, URL: srv.URL}
}

// job is what a run of the prepare job left behind.
type job struct {
	code    int
	log     string
	outputs string            // the job outputs it set
	upload  map[string][]byte // the files in the folder that is uploaded
}

// run runs the prepare job for step "s" and a commit with one file, internal/run.go.
func run(t *testing.T, kms envelope.CloudKMS) job {
	t.Helper()
	loom := tree(t, map[string]string{
		"config/sandbox/s.yaml":       stepsFile,
		"config/sandbox/artifact-key": keyName + "\n",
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
	kms := cloudKMS(t, "", 0)
	j := run(t, kms)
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
	j := run(t, cloudKMS(t, "", 0))
	if len(j.upload) != 2 {
		t.Errorf("%d files to upload, want 2", len(j.upload))
	}
	for name, data := range j.upload {
		for _, plain := range []string{"package run", "internal/run.go", "permissions", "readable"} {
			if bytes.Contains(data, []byte(plain)) {
				t.Errorf("%s holds the plaintext %q", name, plain)
			}
		}
	}
}

// Scenario: Cloud KMS refuses (spec step-artifacts), from the first file or only after it.
func TestCloudKMSRefuses(t *testing.T) {
	const refusal = "Permission 'cloudkms.cryptoKeyVersions.useToEncrypt' denied on resource"
	for allowed := range int32(2) {
		j := run(t, cloudKMS(t, refusal, allowed))
		if j.code == 0 {
			t.Errorf("after %d files: the job succeeded", allowed)
		}
		if !strings.Contains(j.log, refusal) || strings.Contains(j.log, token) {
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
