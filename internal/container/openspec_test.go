package container_test

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/container/containertest"
)

const repoRoot = "../.."

// openspecFiles gives all of loom's openspec/ folder as workspace files (path: content).
func openspecFiles(t *testing.T) map[string]string {
	t.Helper()
	files := map[string]string{}
	root := filepath.Join(repoRoot, "openspec")
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(repoRoot, p)
		files[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func validateAll(t *testing.T, files map[string]string) (string, error) {
	t.Helper()
	a := agent(t, files, "permissions:\n  readable: [\"/*\"]\n")
	a.Image = containertest.AgentImage(t)
	var out bytes.Buffer
	err := a.Run(&out, &out, "openspec", "validate", "--all", "--strict")
	return out.String(), err
}

// Scenario: Loom's own specs and Changes (spec agent-sandbox).
func TestAgentOpenSpecAcceptsLoomsOwnFiles(t *testing.T) {
	if out, err := validateAll(t, openspecFiles(t)); err != nil {
		t.Errorf("openspec validate --all --strict failed: %v\n%s", err, out)
	}
}

// Scenario: A requirement that is too long (spec agent-sandbox).
func TestAgentOpenSpecRefusesLongRequirement(t *testing.T) {
	files := openspecFiles(t)
	files["openspec/specs/too-long/spec.md"] = "# too-long Specification\n\n## Purpose\n\nShows a requirement that is too long for OpenSpec.\n\n" +
		"## Requirements\n\n### Requirement: A long one\nThe system SHALL " + strings.Repeat("keep going ", 55) + "\n\n" +
		"#### Scenario: It is long\n- **WHEN** it is checked\n- **THEN** it is refused\n"
	out, err := validateAll(t, files)
	if err == nil {
		t.Fatalf("openspec accepted a requirement of more than 500 characters:\n%s", out)
	}
	if !strings.Contains(out, "spec/too-long") || !strings.Contains(out, "Requirement text is very long (>500 characters)") {
		t.Errorf("the output doesn't name the spec and the message:\n%s", out)
	}
}

func readRepo(t *testing.T, rel string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// pin gives the value of `name=` (or `ARG name=`) at the start of a line.
func pin(t *testing.T, text []byte, prefix, file string) string {
	t.Helper()
	m := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(prefix) + `(\S+)$`).FindSubmatch(text)
	if m == nil {
		t.Fatalf("%s has no line starting with %s", file, prefix)
	}
	return string(m[1])
}

// Scenario: The image and ci differ (spec agent-sandbox): Deno's version and hash, deno.json and deno.lock.
func TestAgentImageAndCiPinTheSame(t *testing.T) {
	var bad []string
	for _, f := range []string{"deno.json", "deno.lock"} {
		if !bytes.Equal(readRepo(t, "images/agent/"+f), readRepo(t, "config/openspec/"+f)) {
			bad = append(bad, "images/agent/"+f+" and config/openspec/"+f)
		}
	}
	if len(bad) > 0 {
		t.Errorf("the image and ci have different OpenSpec pins, these files differ: %s", strings.Join(bad, ", "))
	}

	cf := readRepo(t, "images/agent/Containerfile")
	version := pin(t, cf, "ARG DENO_VERSION=", "images/agent/Containerfile")
	sum := pin(t, cf, "ARG DENO_SHA256=", "images/agent/Containerfile")
	sh, err := os.ReadFile(filepath.Join(repoRoot, "scripts", "openspec.sh"))
	if err != nil {
		if os.Getenv("LOOM_CONTAINER_TESTS") != "" {
			t.Fatalf("LOOM_CONTAINER_TESTS is set but scripts/openspec.sh can't be read: %v", err)
		}
		t.Skipf("scripts/openspec.sh is missing, so Deno's pins weren't checked against it: %v", err)
	}
	if v := pin(t, sh, "DENO_VERSION=", "scripts/openspec.sh"); v != version {
		t.Errorf("Deno's version differs: scripts/openspec.sh has %s, images/agent/Containerfile %s", v, version)
	}
	if s := pin(t, sh, "DENO_SHA256=", "scripts/openspec.sh"); s != sum {
		t.Errorf("Deno's SHA-256 differs: scripts/openspec.sh has %s, images/agent/Containerfile %s", s, sum)
	}
}

// buildFails builds the stage target of a copy of the image's folder, changed by change, and requires that the build
// fails with want in its output. It shows the output when the build succeeds or want is missing.
func buildFails(t *testing.T, want, target string, change func(dir string) []string) {
	t.Helper()
	if _, err := exec.LookPath("podman"); err != nil {
		if os.Getenv("LOOM_CONTAINER_TESTS") != "" {
			t.Fatal("LOOM_CONTAINER_TESTS is set but there is no podman")
		}
		t.Skip("no podman")
	}
	dir := t.TempDir()
	entries, err := os.ReadDir(containertest.AgentImageFolder)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(containertest.AgentImageFolder, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, e.Name()), b, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	args := append([]string{"build", "--no-cache", "--target", target, "--file", filepath.Join(dir, "Containerfile")}, change(dir)...)
	out, err := exec.Command("podman", append(args, dir)...).CombinedOutput()
	if err == nil {
		t.Errorf("the build succeeded with a download that isn't the pinned one:\n%s", out)
	} else if !strings.Contains(string(out), want) {
		t.Errorf("the build failed, but its output doesn't have %q:\n%s", want, out)
	}
}

// Scenario: A download that isn't the pinned one (spec agent-sandbox): Deno's.
func TestAgentImageBuildRefusesOtherDeno(t *testing.T) {
	buildFails(t, "did NOT match", "openspec", func(string) []string {
		return []string{"--build-arg", "DENO_SHA256=" + strings.Repeat("0", 64)}
	})
}

// Scenario: A download that isn't the pinned one (spec agent-sandbox): a package's.
func TestAgentImageBuildRefusesOtherPackage(t *testing.T) {
	buildFails(t, "Tarball checksum did not match", "openspec", func(dir string) []string {
		p := filepath.Join(dir, "deno.lock")
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		re := regexp.MustCompile(`"integrity": "sha512-[A-Za-z0-9+/]{4}`)
		if !re.Match(b) {
			t.Fatal("deno.lock has no integrity hash")
		}
		b = re.ReplaceAll(b, []byte(`"integrity": "sha512-AAAA`))
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
		return nil
	})
}
