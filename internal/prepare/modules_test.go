package prepare_test

import (
	"archive/tar"
	"bytes"
	"io"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare/moduletest"
)

const opensGoMod = "instructions: Write it.\npermissions:\n  readable: [\"/go.mod\", \"/internal/\"]\n"

// needsThread gives the files of a commit whose code uses the module that moduletest's proxy has.
func needsThread() map[string]string {
	return map[string]string{"go.mod": moduletest.GoMod, "go.sum": moduletest.GoSum, "internal/loomed/loomed_test.go": moduletest.Test}
}

// Scenario: A commit that needs another module (spec step-artifacts).
func TestACommitThatNeedsAnotherModule(t *testing.T) {
	kms := envelopetest.CloudKMS(t, "", 0)
	j := runOn(t, kms, opensGoMod, needsThread(), map[string]string{"GOPROXY": moduletest.Proxy(t)})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	want := append(slices.Sorted(maps.Keys(needsThread())), "vendor/example.com/thread/thread.go", "vendor/modules.txt")
	if got := packed(t, open(t, kms, j, "workspace.tar.sealed")); !slices.Equal(got, want) {
		t.Errorf("handed on %q, want %q", got, want)
	}
}

// Scenario: A module that isn't the one in go.sum (spec step-artifacts).
func TestAModuleThatIsNotTheOneInGoSum(t *testing.T) {
	commit := needsThread()
	commit["go.sum"] = strings.Replace(commit["go.sum"], "h1:M", "h1:N", 1)
	nothingHandedOn(t, commit, moduletest.Proxy(t), "checksum mismatch")
}

// Scenario: A module that can't be had (spec step-artifacts).
func TestAModuleThatCannotBeHad(t *testing.T) {
	moduletest.Proxy(t)
	nothingHandedOn(t, needsThread(), "file://"+t.TempDir(), "example.com/thread@v1.0.0")
}

// nothingHandedOn checks that the job fails on commit, with message, Go's, in one annotation, and uploads nothing.
func nothingHandedOn(t *testing.T, commit map[string]string, proxy, message string) {
	t.Helper()
	j := runOn(t, envelopetest.CloudKMS(t, "", 0), opensGoMod, commit, map[string]string{"GOPROXY": proxy})
	if j.code == 0 {
		t.Error("the job succeeded")
	}
	if !strings.HasPrefix(j.log, "::error::prepare: ") || !strings.Contains(j.log, message) || strings.Count(j.log, "\n") != 1 {
		t.Errorf("the log isn't one error with %q:\n%s", message, j.log)
	}
	if len(j.upload) > 0 || j.outputs != "" {
		t.Errorf("%d files to upload, job outputs %q; want none", len(j.upload), j.outputs)
	}
}

// Scenario: A step that doesn't open go.mod (spec step-artifacts). A download would fail.
func TestAStepThatDoesNotOpenGoMod(t *testing.T) {
	kms := envelopetest.CloudKMS(t, "", 0)
	moduletest.Proxy(t)
	j := runOn(t, kms, stepsFile, needsThread(), map[string]string{"GOPROXY": "off"})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got, want := packed(t, open(t, kms, j, "workspace.tar.sealed")), slices.Sorted(maps.Keys(needsThread())); !slices.Equal(got, want) {
		t.Errorf("handed on %q, want %q", got, want)
	}
}

// packed gives the names of the files in the archive data, sorted.
func packed(t *testing.T, data []byte) []string {
	t.Helper()
	var names []string
	r := tar.NewReader(bytes.NewReader(data))
	for {
		h, err := r.Next()
		if err == io.EOF {
			slices.Sort(names)
			return names
		}
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, h.Name)
	}
}
