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
	"strings"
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
// refusal, it answers every call with it.
func cloudKMS(t *testing.T, refusal string) envelope.CloudKMS {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if refusal != "" || r.Header.Get("Authorization") != "Bearer "+token {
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
	return j
}

// Scenario: A step's commit (spec step-artifacts).
func TestAStepsCommit(t *testing.T) {
	kms := cloudKMS(t, "")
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
