package prepare_test

import (
	"archive/tar"
	"bytes"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare"
	"github.com/tunnel49/loom/internal/prepare/cargotest"
	"github.com/tunnel49/loom/internal/prepare/moduletest"
)

const asksForCargo = "instructions: Write it.\npackages: cargo\npermissions:\n  readable: [\"/Cargo.toml\", \"/Cargo.lock\", \"/vendor/\", \"/crates/\"]\n"

// packageFiles are the files under vendor/ that cargotest's stand-in hands on, with their paths in the workspace.
func packageFiles() map[string]string {
	files := map[string]string{}
	for name, content := range cargotest.Package() {
		files["vendor/"+name] = content
	}
	return files
}

// contents gives the files in the archive data, by name.
func contents(t *testing.T, data []byte) map[string]string {
	t.Helper()
	files := map[string]string{}
	r := tar.NewReader(bytes.NewReader(data))
	for {
		h, err := r.Next()
		if err == io.EOF {
			return files
		}
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		files[h.Name] = string(body)
	}
}

// handedOn runs the prepare job for definition and commit, and gives the files it hands on, by name.
func handedOn(t *testing.T, definition string, commit, more map[string]string) map[string]string {
	t.Helper()
	kms := envelopetest.CloudKMS(t, "", 0)
	j := runOn(t, kms, definition, commit, more)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	return contents(t, open(t, kms, j, "workspace.tar.sealed"))
}

// wantFiles checks that got holds the files commit and extra do, and no other.
func wantFiles(t *testing.T, got, commit, extra map[string]string) {
	t.Helper()
	want := maps.Clone(commit)
	maps.Copy(want, extra)
	if !maps.Equal(got, want) {
		t.Errorf("handed on %q, want %q", slices.Sorted(maps.Keys(got)), slices.Sorted(maps.Keys(want)))
	}
}

// Scenario: A commit that needs a package (spec step-artifacts). Cargo is told to leave Cargo.lock as it is.
func TestACommitThatNeedsARustPackage(t *testing.T) {
	c := cargotest.Install(t, cargotest.Package(), "")
	commit := cargotest.Commit()
	wantFiles(t, handedOn(t, asksForCargo, commit, nil), commit, packageFiles())
	calls := c.Calls(t)
	if len(calls) != 4 || !strings.HasPrefix(calls[2], "args vendor --locked --manifest-path ") || !strings.Contains(calls[2], "/Cargo.toml ") ||
		!strings.HasSuffix(calls[2], "/vendor") {
		t.Errorf("Cargo was run as %q", calls)
	}
}

// Scenario: A commit that needs no package (spec step-artifacts).
func TestACommitThatNeedsNoRustPackage(t *testing.T) {
	cargotest.Install(t, nil, "")
	commit := map[string]string{"Cargo.toml": cargotest.CargoToml, "Cargo.lock": cargotest.OwnLock,
		"crates/app/Cargo.toml": cargotest.OwnAppToml, "crates/app/src/lib.rs": cargotest.OwnAppLib}
	wantFiles(t, handedOn(t, asksForCargo, commit, nil), commit, nil)
}

// nothingHandedOnForCargo checks that the job fails on commit, with a log that is one error and holds each of messages,
// uploads nothing, and, when ran is false, never started Cargo.
func nothingHandedOnForCargo(t *testing.T, c *cargotest.Cargo, commit map[string]string, ran bool, messages ...string) {
	t.Helper()
	j := runOn(t, envelopetest.CloudKMS(t, "", 0), asksForCargo, commit, nil)
	if j.code == 0 {
		t.Error("the job succeeded")
	}
	if !strings.HasPrefix(j.log, "::error::prepare: ") || strings.Count(j.log, "\n") != 1 {
		t.Errorf("the log isn't one error:\n%s", j.log)
	}
	for _, m := range messages {
		if !strings.Contains(j.log, m) {
			t.Errorf("the log doesn't hold %q:\n%s", m, j.log)
		}
	}
	if len(j.upload) > 0 || j.outputs != "" {
		t.Errorf("%d files to upload, job outputs %q; want none", len(j.upload), j.outputs)
	}
	if got := len(c.Calls(t)) > 0; got != ran {
		t.Errorf("Cargo was run: %t, want %t", got, ran)
	}
}

// Scenario: A package from somewhere else (spec step-artifacts), from a git address and from another registry.
func TestARustPackageFromSomewhereElse(t *testing.T) {
	for _, source := range []string{"git+https://example.com/a/b?rev=1#0123456789abcdef", "registry+https://example.com/index", "sparse+https://example.com/index/"} {
		c := cargotest.Install(t, cargotest.Package(), "")
		commit := cargotest.Commit()
		commit["Cargo.lock"] = strings.Replace(commit["Cargo.lock"], cargotest.Crates, source, 1)
		nothingHandedOnForCargo(t, c, commit, false, source)
	}
	// The same, as a dependency that names its package's source.
	c := cargotest.Install(t, cargotest.Package(), "")
	commit := cargotest.Commit()
	commit["Cargo.lock"] = strings.Replace(commit["Cargo.lock"], ` "vendored",`, ` "vendored 0.1.0 (git+https://example.com/a)",`, 1)
	nothingHandedOnForCargo(t, c, commit, false, "git+https://example.com/a")
}

// Scenario: A Cargo.lock that isn't written as Cargo writes it (spec step-artifacts).
func TestACargoLockThatIsNotWrittenAsCargoWritesIt(t *testing.T) {
	const line = `"source" = "\u0067it+https://example.com/a"`
	c := cargotest.Install(t, cargotest.Package(), "")
	commit := cargotest.Commit()
	commit["Cargo.lock"] += line + "\n"
	n := strings.Count(commit["Cargo.lock"], "\n")
	nothingHandedOnForCargo(t, c, commit, false, line, "line "+strconv.Itoa(n))
}

// Scenario: A package that isn't the one in Cargo.lock (spec step-artifacts). Cargo's message is the stand-in's.
func TestARustPackageThatIsNotTheOneInCargoLock(t *testing.T) {
	const message = "error: the listed checksum of `vendored v0.1.0` has changed"
	c := cargotest.Install(t, nil, message)
	nothingHandedOnForCargo(t, c, cargotest.Commit(), true, message)
}

// Scenario: A package that can't be had (spec step-artifacts), and a Cargo.lock that doesn't fit the Cargo.toml files.
func TestARustPackageThatCannotBeHad(t *testing.T) {
	for _, message := range []string{"error: failed to download `vendored v0.1.0`", "error: the lock file needs to be updated but --locked was passed"} {
		c := cargotest.Install(t, nil, message)
		nothingHandedOnForCargo(t, c, cargotest.Commit(), true, message)
		if calls := c.Calls(t); !strings.Contains(calls[2], " --locked ") {
			t.Errorf("Cargo was run as %q, without --locked", calls)
		}
	}
}

// Scenario: A package with a file named like a secret (spec step-artifacts).
func TestARustPackageWithAFileNamedLikeASecret(t *testing.T) {
	pkg := cargotest.Package()
	pkg["vendored/tests/server.pem"] = "not a key\n"
	c := cargotest.Install(t, pkg, "")
	nothingHandedOnForCargo(t, c, cargotest.Commit(), true, "vendor/vendored/tests/server.pem")
}

// Case (spec step-artifacts, "The Rust packages a commit needs come with it"): a file named like a secret among the
// commit's own files, outside vendor/, is left out as before, and the job succeeds.
func TestASecretFileOfTheCommitItselfIsLeftOut(t *testing.T) {
	cargotest.Install(t, cargotest.Package(), "")
	commit := cargotest.Commit()
	own := maps.Clone(commit)
	commit["crates/app/tests/server.pem"] = "not a key\n"
	commit["crates/app/.env"] = "A=b\n"
	wantFiles(t, handedOn(t, asksForCargo, commit, nil), own, packageFiles())
}

// Scenario: A definition that doesn't ask for them (spec step-artifacts).
func TestADefinitionThatDoesNotAskForRustPackages(t *testing.T) {
	c := cargotest.Install(t, cargotest.Package(), "")
	commit := cargotest.Commit()
	wantFiles(t, handedOn(t, "instructions: Write it.\npermissions:\n  readable: [\"/Cargo.toml\", \"/Cargo.lock\", \"/crates/\"]\n", commit, nil), commit, nil)
	if calls := c.Calls(t); len(calls) > 0 {
		t.Errorf("Cargo was run: %q", calls)
	}
}

// Scenario: A repository with Go and Rust (spec step-artifacts).
func TestARepositoryWithGoAndRust(t *testing.T) {
	c := cargotest.Install(t, cargotest.Package(), "")
	commit := needsThread()
	maps.Copy(commit, cargotest.Commit())
	proxy := map[string]string{"GOPROXY": moduletest.Proxy(t)}
	const reads = "\"/go.mod\", \"/internal/\", \"/Cargo.toml\", \"/Cargo.lock\", \"/vendor/\", \"/crates/\""

	rust := handedOn(t, "instructions: Write it.\npackages: cargo\npermissions:\n  readable: ["+reads+"]\n", commit, proxy)
	wantFiles(t, rust, commit, packageFiles())

	if len(c.Calls(t)) == 0 {
		t.Fatal("the step that asks for Rust packages didn't run Cargo")
	}
	ran := len(c.Calls(t))
	golang := handedOn(t, "instructions: Write it.\npermissions:\n  readable: ["+reads+"]\n", commit, proxy)
	wantFiles(t, golang, commit, map[string]string{"vendor/example.com/thread/thread.go": "package thread\n\nconst Colour = \"red\"\n",
		"vendor/modules.txt": golang["vendor/modules.txt"]})
	if _, ok := golang["vendor/modules.txt"]; !ok {
		t.Error("the step that doesn't ask got no Go module")
	}
	if got := len(c.Calls(t)); got != ran {
		t.Errorf("the step that doesn't ask ran Cargo: %q", c.Calls(t)[ran:])
	}
}

// Scenario: A commit with its own settings (spec step-artifacts). Cargo starts in an empty folder, so it finds neither file.
func TestACommitWithItsOwnCargoSettings(t *testing.T) {
	c := cargotest.Install(t, cargotest.Package(), "")
	commit := cargotest.Commit()
	commit[".cargo/config.toml"] = "[source.crates-io]\nreplace-with = \"elsewhere\"\n[source.elsewhere]\nregistry = \"https://example.com/index\"\n"
	commit["rust-toolchain.toml"] = "[toolchain]\nchannel = \"1.0.0\"\n"
	def := strings.Replace(asksForCargo, `"/crates/"`, `"/crates/", "/.cargo/", "/rust-toolchain.toml"`, 1)
	wantFiles(t, handedOn(t, def, commit, nil), commit, packageFiles())
	calls := c.Calls(t)
	if len(calls) != 4 || calls[1] != "toolchain stable" || calls[3] != "found " {
		t.Fatalf("Cargo was run as %q, want the runner's toolchain, stable, named, in a folder with nothing in it", calls)
	}
	if strings.Contains(calls[2], "--config") {
		t.Errorf("Cargo was given a setting: %q", calls[2])
	}
}

// Scenario: A commit whose vendor is a link (spec step-artifacts).
func TestACommitWhoseVendorIsALink(t *testing.T) {
	cargotest.Install(t, cargotest.Package(), "")
	outside := tree(t, map[string]string{"keep.txt": "mine\n"})
	commit := tree(t, cargotest.Commit())
	if err := os.Symlink(outside, filepath.Join(commit, "vendor")); err != nil {
		t.Fatal(err)
	}
	loom := tree(t, map[string]string{"config/sandbox/s.yaml": asksForCargo})
	out := t.TempDir()
	if _, err := prepare.Run(loom, "s", commit, out, "", func(string) string { return "" }); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(out, "workspace.tar"))
	if err != nil {
		t.Fatal(err)
	}
	wantFiles(t, contents(t, data), cargotest.Commit(), packageFiles())
	left, err := os.ReadDir(outside)
	if err != nil || len(left) != 1 || left[0].Name() != "keep.txt" {
		t.Errorf("the folder outside holds %v, %v; want keep.txt alone", left, err)
	}
	if kept, err := os.ReadFile(filepath.Join(outside, "keep.txt")); err != nil || string(kept) != "mine\n" {
		t.Errorf("keep.txt = %q, %v", kept, err)
	}
}

// Scenario: A commit with a vendor folder of its own (spec step-artifacts).
func TestACommitWithAVendorFolderOfItsOwn(t *testing.T) {
	cargotest.Install(t, cargotest.Package(), "")
	commit := cargotest.Commit()
	commit["vendor/vendored/src/lib.rs"] = "pub fn three() -> i32 {\n    4\n}\n"
	commit["vendor/other.txt"] = "not a package\n"
	own := cargotest.Commit()
	got := handedOn(t, asksForCargo, commit, nil)
	wantFiles(t, got, own, packageFiles())
}

// Case (spec step-artifacts, "The Rust packages a commit needs come with it"): a Cargo.lock that isn't there stops the job.
func TestACommitWithNoCargoLock(t *testing.T) {
	c := cargotest.Install(t, nil, "")
	commit := cargotest.Commit()
	delete(commit, "Cargo.lock")
	nothingHandedOnForCargo(t, c, commit, false, "Cargo.lock")
}
