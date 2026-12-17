package definition_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/definition"
)

// Scenario: A malformed pattern (spec sandbox-definition).
func TestMalformedPatternIsRejected(t *testing.T) {
	for _, tc := range []struct{ name, pattern string }{
		{"parent folder", "/internal/../secrets"},
		{"empty segment", "/internal//run"},
		{"colon", "/C:/internal"},
		{"comma", "/a,b"},
	} {
		for _, list := range []string{"permissions:\n  readable", "permissions:\n  writable", "policy:\n  allow"} {
			t.Run(tc.name+" in "+strings.ReplaceAll(list, "\n ", ""), func(t *testing.T) {
				_, err := definition.Parse([]byte(list + ": [\"" + tc.pattern + "\"]\n"))
				if err == nil {
					t.Fatalf("definition with %q was accepted", tc.pattern)
				}
				if !strings.Contains(err.Error(), tc.pattern) {
					t.Errorf("error %q doesn't name the pattern %q", err, tc.pattern)
				}
			})
		}
	}
}

// Scenario: A malformed pattern (spec sandbox-definition), the contrast: well-formed patterns
// in every list are accepted.
func TestWellFormedPatternsAreAccepted(t *testing.T) {
	_, err := definition.Parse([]byte(`
permissions:
  readable: ["/README.md", "/internal/", "!*_test.go", "*.md"]
  writable: ["/internal/**/*_test.go"]
policy:
  allow: ["/internal/**/*_test.go"]
`))
	if err != nil {
		t.Fatal(err)
	}
}

// Scenario: An exception under a matched folder (spec sandbox-definition): patterns match as
// .gitignore would, so an exception can't re-include a file under a folder already matched.
func TestExceptionUnderMatchedFolder(t *testing.T) {
	for _, tc := range []struct {
		readable string
		path     string
		want     bool
	}{
		{`["/internal/", "!*_test.go"]`, "internal/run/run_test.go", true},
		{`["/internal/", "!*_test.go"]`, "internal/run/run.go", true},
		{`["/internal/**", "!*_test.go"]`, "internal/run/run_test.go", true},
		{`["/internal/**/*.go", "!*_test.go"]`, "internal/run/run_test.go", false},
		{`["/internal/**/*.go", "!*_test.go"]`, "internal/run/run.go", true},
		{`["/internal/**/*.go", "!*_test.go"]`, "internal/run.go", true},
		{`["/internal/"]`, "README.md", false},
		{`["/internal/"]`, "cmd/internal/x.go", false},
		{`["internal/"]`, "cmd/internal/x.go", true},
		{`["run/"]`, "internal/run/run.go", true},
		{`["*.md"]`, "docs/a/b.md", true},
		{`["/*.md"]`, "docs/b.md", false},
		{`["/"]`, "docs/b.md", true},
	} {
		t.Run(tc.readable+" "+tc.path, func(t *testing.T) {
			d, err := definition.Parse([]byte("permissions:\n  readable: " + tc.readable + "\n"))
			if err != nil {
				t.Fatal(err)
			}
			if got := d.Readable(tc.path); got != tc.want {
				t.Errorf("Readable(%q) = %v, want %v", tc.path, got, tc.want)
			}
		})
	}
}
