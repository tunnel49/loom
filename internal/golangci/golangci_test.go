package golangci_test

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// lint writes the files (name to content) as a module in a temporary folder and runs golangci-lint there with
// config/golangci.yaml. It gives the output and whether the linter failed.
func lint(t *testing.T, files map[string]string) (string, bool) {
	t.Helper()
	config, err := filepath.Abs("../../config/golangci.yaml")
	if err != nil {
		t.Fatal(err)
	}
	// Read here, so that Go's test cache sees the file and runs the test again when it changes.
	if _, err := os.ReadFile(config); err != nil {
		t.Fatal(err)
	}
	bin, err := exec.LookPath("golangci-lint")
	if err != nil {
		t.Skip("no golangci-lint")
	}
	dir := t.TempDir()
	files["go.mod"] = "module example.com/m\n\ngo 1.21\n"
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(bin, "run", "--config", config, "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOCACHE="+filepath.Join(t.TempDir(), "gocache"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		if exit := (*exec.ExitError)(nil); !errors.As(err, &exit) {
			t.Fatal(err)
		}
	}
	return string(out), err != nil
}

// findings gives the lines of the output that name a file, a line and a linter.
func findings(out string) []string {
	re := regexp.MustCompile(`^\S+\.go:\d+:\d+: .*\((\w+)\)$`)
	var lines []string
	for _, l := range strings.Split(out, "\n") {
		if re.MatchString(strings.TrimSpace(l)) {
			lines = append(lines, l)
		}
	}
	return lines
}

func wantFinding(t *testing.T, out string, failed bool, file, linter string, n int) {
	t.Helper()
	if !failed {
		t.Fatalf("golangci-lint did not fail:\n%s", out)
	}
	got := 0
	for _, l := range findings(out) {
		if strings.HasPrefix(l, file+":") && strings.HasSuffix(l, "("+linter+")") {
			got++
		}
	}
	if got != n {
		t.Fatalf("want %d findings of %s in %s, got %d:\n%s", n, linter, file, got, out)
	}
}

func wantNothing(t *testing.T, out string, failed bool) {
	t.Helper()
	if failed || len(findings(out)) > 0 {
		t.Fatalf("want no findings, got:\n%s", out)
	}
}

// ifs gives a function of the given name whose cognitive complexity is n.
func ifs(name string, n int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "func %s(x int) int {\n", name)
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "\tif x == %d {\n\t\tx++\n\t}\n", i)
	}
	b.WriteString("\treturn x\n}\n")
	return b.String()
}

// Scenario: An ignored error (spec go-linters).
func TestIgnoredError(t *testing.T) {
	out, failed := lint(t, map[string]string{"a.go": "package a\n\nimport \"os\"\n\nfunc F() {\n\tos.WriteFile(\"x\", nil, 0o600)\n}\n"})
	wantFinding(t, out, failed, "a.go:6", "errcheck", 1)
}

// Scenario: An error that nothing can be done about (spec go-linters).
func TestErrorNothingCanBeDone(t *testing.T) {
	out, failed := lint(t, map[string]string{"a.go": `package a

import "os"

func F() error {
	f, err := os.Open("x")
	if err != nil {
		return err
	}
	defer f.Close()
	os.Remove("y")
	return nil
}
`})
	wantNothing(t, out, failed)
}

// Scenario: A comparison that misses a wrapped error (spec go-linters).
func TestComparisonMissesWrapped(t *testing.T) {
	out, failed := lint(t, map[string]string{"a.go": "package a\n\nimport \"io\"\n\nfunc F(err error) bool {\n\treturn err == io.EOF\n}\n"})
	wantFinding(t, out, failed, "a.go:6", "errorlint", 1)
}

// Scenario: A function that is too complex (spec go-linters).
func TestTooComplex(t *testing.T) {
	out, failed := lint(t, map[string]string{"a.go": "package a\n\n" + ifs("Over", 31) + "\n" + ifs("At", 30)})
	wantFinding(t, out, failed, "a.go:3", "gocognit", 1)
	if n := len(findings(out)); n != 1 {
		t.Fatalf("want 1 finding, got %d:\n%s", n, out)
	}
}

// Scenario: A long fake server in a test (spec go-linters).
func TestLongFakeServerInTest(t *testing.T) {
	body := "import \"io\"\n\nfunc W(w io.Writer) {\n\tio.WriteString(w, \"x\")\n}\n\n" + ifs("Long", 31)
	for name, file := range map[string]string{
		"a_test file": "server_test.go",
		"test folder": "servertest/server.go",
	} {
		t.Run(name, func(t *testing.T) {
			pkg := "package a_test\n\n"
			if strings.HasPrefix(file, "servertest") {
				pkg = "package servertest\n\n"
			}
			out, failed := lint(t, map[string]string{file: pkg + body})
			wantNothing(t, out, failed)
		})
	}
}

// Scenario: A test inside the package it tests (spec go-linters).
func TestTestInsidePackage(t *testing.T) {
	out, failed := lint(t, map[string]string{
		"tally.go":        "package tally\n\nfunc Add(a, b int) int { return a + b }\n",
		"inside_test.go":  "package tally\n\nimport \"testing\"\n\nfunc TestInside(t *testing.T) { _ = Add(1, 2) }\n",
		"outside_test.go": "package tally_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m\"\n)\n\nfunc TestOutside(t *testing.T) { _ = tally.Add(1, 2) }\n",
		"export_test.go":  "package tally\n\nvar Exported = Add\n",
	})
	wantFinding(t, out, failed, "inside_test.go", "testpackage", 1)
	if n := len(findings(out)); n != 1 {
		t.Fatalf("want 1 finding, got %d:\n%s", n, out)
	}
}

// Scenario: Many findings of one kind (spec go-linters).
func TestManyFindings(t *testing.T) {
	var b strings.Builder
	b.WriteString("package a\n\nimport \"os\"\n\nfunc F() {\n")
	for i := 0; i < 60; i++ {
		b.WriteString("\tos.WriteFile(\"x\", nil, 0o600)\n")
	}
	b.WriteString("}\n")
	out, failed := lint(t, map[string]string{"a.go": b.String()})
	wantFinding(t, out, failed, "a.go", "errcheck", 60)
}

// Scenario: Many findings of one kind (spec go-linters).
func TestTwoFindingsOnOneLine(t *testing.T) {
	out, failed := lint(t, map[string]string{"a.go": "package a\n\nimport \"io\"\n\nfunc F(err error) bool {\n\treturn err == io.EOF || err == io.ErrUnexpectedEOF\n}\n"})
	wantFinding(t, out, failed, "a.go:6", "errorlint", 2)
}

const eofFunc = "package a\n\nimport \"io\"\n\nfunc F(err error) bool {\n\treturn err == io.EOF %s\n}\n"

// Scenario: An exemption with a reason (spec go-linters).
func TestExemptionWithReason(t *testing.T) {
	out, failed := lint(t, map[string]string{"a.go": fmt.Sprintf(eofFunc, "//nolint:errorlint // the reader never wraps it")})
	wantNothing(t, out, failed)
}

// Scenario: An exemption that says too little (spec go-linters).
func TestExemptionSaysTooLittle(t *testing.T) {
	for name, comment := range map[string]string{
		"no reason": "//nolint:errorlint",
		"no linter": "//nolint // the reader never wraps it",
	} {
		t.Run(name, func(t *testing.T) {
			out, failed := lint(t, map[string]string{"a.go": fmt.Sprintf(eofFunc, comment)})
			wantFinding(t, out, failed, "a.go:6", "nolintlint", 1)
		})
	}
}

// Scenario: An exemption that nothing needs (spec go-linters).
func TestExemptionNothingNeeds(t *testing.T) {
	out, failed := lint(t, map[string]string{"a.go": "package a\n\nfunc F() int {\n\treturn 1 //nolint:errcheck // not needed\n}\n"})
	wantFinding(t, out, failed, "a.go:4", "nolintlint", 1)
}
