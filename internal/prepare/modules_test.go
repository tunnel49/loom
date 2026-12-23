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

const opensBothGoMods = "instructions: Write it.\npermissions:\n  readable: [\"/go.mod\", \"/build/go.mod\", \"/internal/\", \"/build/\"]\n"

// needsThreadTwice gives the files of a commit with two Go modules, in the root and in build/, whose code each uses the module that
// moduletest's proxy has.
func needsThreadTwice() map[string]string {
	c := needsThread()
	c["build/go.mod"] = strings.Replace(moduletest.GoMod, "example.com/loomed", "example.com/loomed/build", 1)
	c["build/go.sum"] = moduletest.GoSum
	c["build/loomed_test.go"] = moduletest.Test
	return c
}

// Scenario: A commit with two Go modules (spec step-artifacts). Go finds what each needs from its own folder.
func TestACommitWithTwoGoModules(t *testing.T) {
	kms := envelopetest.CloudKMS(t, "", 0)
	commit := needsThreadTwice()
	j := runOn(t, kms, opensBothGoMods, commit, map[string]string{"GOPROXY": moduletest.Proxy(t)})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	want := append(slices.Sorted(maps.Keys(commit)), "build/vendor/example.com/thread/thread.go", "build/vendor/modules.txt",
		"vendor/example.com/thread/thread.go", "vendor/modules.txt")
	slices.Sort(want)
	if got := packed(t, open(t, kms, j, "workspace.tar.sealed")); !slices.Equal(got, want) {
		t.Errorf("handed on %q, want %q", got, want)
	}
}

// Scenario: A step that opens one of two Go modules (spec step-artifacts). A download for build/ would fail.
func TestAStepThatOpensOneOfTwoGoModules(t *testing.T) {
	kms := envelopetest.CloudKMS(t, "", 0)
	commit := needsThreadTwice()
	commit["build/go.sum"] = "" // go mod vendor in build/ would fail
	j := runOn(t, kms, opensGoMod, commit, map[string]string{"GOPROXY": moduletest.Proxy(t)})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	want := append(slices.Sorted(maps.Keys(commit)), "vendor/example.com/thread/thread.go", "vendor/modules.txt")
	slices.Sort(want)
	if got := packed(t, open(t, kms, j, "workspace.tar.sealed")); !slices.Equal(got, want) {
		t.Errorf("handed on %q, want %q", got, want)
	}
}

// Case (spec step-artifacts, "The Go modules a commit needs come with it"): a module that build/ needs can't be had,
// and the error names build/ beside Go's message.
func TestAModuleThatBuildNeedsCannotBeHad(t *testing.T) {
	commit := needsThreadTwice()
	delete(commit, "go.mod") // only build/ needs a module
	delete(commit, "go.sum")
	delete(commit, "internal/loomed/loomed_test.go")
	moduletest.Proxy(t)
	nothingHandedOnFor(t, opensBothGoMods, commit, "file://"+t.TempDir(), "in build/: go mod vendor")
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
	nothingHandedOnFor(t, opensGoMod, commit, proxy, message)
}

// nothingHandedOnFor is nothingHandedOn for a step with definition.
func nothingHandedOnFor(t *testing.T, definition string, commit map[string]string, proxy, message string) {
	t.Helper()
	j := runOn(t, envelopetest.CloudKMS(t, "", 0), definition, commit, map[string]string{"GOPROXY": proxy})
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
