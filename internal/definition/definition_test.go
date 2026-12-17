package definition_test

import (
	"strconv"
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

// Scenario: A general loosening (spec sandbox-definition): anything that is not a named opening
// is rejected before any job runs.
func TestGeneralLooseningIsRejected(t *testing.T) {
	for name, def := range map[string]string{
		"network on":            "network: true\n",
		"added capability":      "capabilities: [NET_ADMIN]\n",
		"credential":            "env:\n  GITHUB_TOKEN: x\n",
		"unknown permission":    "permissions:\n  executable: [\"/run.sh\"]\n",
		"any writable path /":   "permissions:\n  writable: [\"/\"]\n",
		"any writable path **":  "permissions:\n  writable: [\"**\"]\n",
		"any writable path /*":  "permissions:\n  writable: [\"/*\"]\n",
		"any writable path *":   "permissions:\n  writable: [\"*\"]\n",
		"any allowed path /**/": "policy:\n  allow: [\"/**/\"]\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := definition.Parse([]byte(def)); err == nil {
				t.Fatalf("definition accepted:\n%s", def)
			}
		})
	}
}

// Scenario: A definition naming .git (spec sandbox-definition): in any list, in any case, and
// under any name git's core.protectHFS or core.protectNTFS would refuse.
func TestDefinitionNamingGitIsRejected(t *testing.T) {
	for _, pattern := range []string{
		"/.git/config", ".git", "/sub/.GIT/hooks/", "!/.Git/config",
		"/.git./config", "/.git /config", // NTFS drops trailing dots and spaces
		"/git~1/config",      // NTFS short name
		"/.g\u200cit/config", // HFS ignores zero-width characters
		"/.git\ufeff/config",
	} {
		for _, list := range []string{"permissions:\n  readable", "permissions:\n  writable", "policy:\n  allow"} {
			t.Run(pattern+" "+list, func(t *testing.T) {
				_, err := definition.Parse([]byte(list + ": [\"" + pattern + "\"]\n"))
				if err == nil {
					t.Fatalf("definition naming %q was accepted", pattern)
				}
				// Quoted, so a hidden character shows in the message.
				if !strings.Contains(err.Error(), strconv.Quote(pattern)) {
					t.Errorf("error %q doesn't name the pattern", err)
				}
			})
		}
	}
}

// Scenario: A protected name named exactly (spec sandbox-definition), and scenario: A broad
// pattern over a protected name (spec agent-sandbox): a pattern opens a protected name only
// when it names that exact path.
func TestProtectedNamesOpenOnlyByExactPath(t *testing.T) {
	for _, tc := range []struct {
		readable string
		path     string
		want     bool
	}{
		// A protected name named exactly.
		{`["/CLAUDE.md", "**"]`, "CLAUDE.md", true},
		{`["/CLAUDE.md", "**"]`, "internal/CLAUDE.md", false},
		{`["/CLAUDE.md", "**"]`, "internal/run.go", true},
		// A broad pattern over a protected name.
		{`["*.md"]`, "internal/CLAUDE.md", false},
		{`["*.md"]`, "internal/Claude.md", false},
		{`["*.md"]`, "internal/README.md", true},
		{`["/"]`, ".github/workflows/ci.yaml", false},
		{`["/"]`, "internal/.mcp.json", false},
		{`["/"]`, "go.mod", false},
		{`["/"]`, "docs/conventions.md", false},
		{`["/"]`, "openspec/config.yaml", false},
		{`["/"]`, "site/index.html", false},
		{`["/site/"]`, "site/index.html", false},
		{`["/.github/"]`, ".github/workflows/ci.yaml", false},
		{`["/.github/workflows/ci.yaml"]`, ".github/workflows/ci.yaml", true},
		{`["/CLAUDE.md", "!/CLAUDE.md"]`, "CLAUDE.md", false},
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

// Scenario: A private read for a public repository (spec sandbox-definition): a definition that
// opens anything non-public targets only a repository at least as private.
func TestPrivateReadForPublicRepository(t *testing.T) {
	proxies := definition.Proxies{
		"packages":     {Visibility: definition.Public},
		"loom-private": {Visibility: definition.Private},
	}
	for _, tc := range []struct {
		proxy  string
		target definition.Visibility
		ok     bool
	}{
		{"loom-private", definition.Public, false},
		{"loom-private", definition.Internal, false},
		{"loom-private", definition.Private, true},
		{"packages", definition.Public, true},
		{"unknown", definition.Private, false}, // a proxy that isn't known can't be judged
		{"loom-private", "secret", false},      // nor can a target that isn't known
	} {
		t.Run(tc.proxy+" for "+string(tc.target), func(t *testing.T) {
			d, err := definition.Parse([]byte("proxies: [" + tc.proxy + "]\n"))
			if err != nil {
				t.Fatal(err)
			}
			err = d.CheckTarget(tc.target, proxies)
			if tc.ok && err != nil {
				t.Fatalf("rejected: %v", err)
			}
			if !tc.ok {
				if err == nil {
					t.Fatalf("proxy %q accepted for a %s repository", tc.proxy, tc.target)
				}
				if !strings.Contains(err.Error(), tc.proxy) {
					t.Errorf("error %q doesn't name the proxy", err)
				}
			}
		})
	}
}

// Scenario: A malformed scratch size (spec sandbox-definition).
func TestMalformedScratchSizeIsRejected(t *testing.T) {
	for _, size := range []string{"lots", "0G", "-1G", "1.5G", "4T", "G"} {
		t.Run(size, func(t *testing.T) {
			_, err := definition.Parse([]byte("scratch: " + size + "\n"))
			if err == nil {
				t.Fatalf("scratch %q was accepted", size)
			}
			if !strings.Contains(err.Error(), size) {
				t.Errorf("error %q doesn't name the value %q", err, size)
			}
		})
	}
}

// Scenario: A malformed scratch size (spec sandbox-definition), the contrast: sizes in whole
// megabytes or gigabytes are accepted and read in bytes.
func TestScratchSize(t *testing.T) {
	for size, want := range map[string]int64{"512M": 512 << 20, "4G": 4 << 30} {
		d, err := definition.Parse([]byte("scratch: " + size + "\n"))
		if err != nil {
			t.Fatalf("scratch %q: %v", size, err)
		}
		if got := d.ScratchBytes(); got != want {
			t.Errorf("scratch %q is %d bytes, want %d", size, got, want)
		}
	}
}
