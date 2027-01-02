package definition_test

import (
	"os"
	"reflect"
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
		"any allowed path /**/": "policy:\n  allow: [\"/**/\"]\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := definition.Parse([]byte(def)); err == nil {
				t.Fatalf("definition accepted:\n%s", def)
			}
		})
	}
}

// Scenario: Every path writable in a review (spec sandbox-definition).
func TestEveryPathWritableInAReview(t *testing.T) {
	for _, p := range []string{"/", "**", "/*", "*"} {
		d, err := definition.Parse([]byte("result: findings\npermissions:\n  writable: [" + strconv.Quote(p) + "]\n"))
		if err != nil {
			t.Errorf("%s: %v", p, err)
			continue
		}
		if !d.Writable("docs/b.md") {
			t.Errorf("%s: a file isn't writable", p)
		}
	}
}

// Scenario: Every path writable with another result (spec sandbox-definition).
func TestEveryPathWritableWithAnotherResult(t *testing.T) {
	for _, result := range []string{"", "result: answer\n", "result: tasks\n"} {
		for _, p := range []string{"/", "**", "/*", "*"} {
			_, err := definition.Parse([]byte(result + "permissions:\n  writable: [" + strconv.Quote(p) + "]\n"))
			if err == nil || !strings.Contains(err.Error(), strconv.Quote(p)) {
				t.Errorf("%q, %s: err = %v; want a refusal naming the pattern", result, p, err)
			}
		}
	}
}

// Scenario: Every path allowed (spec sandbox-definition).
func TestEveryPathAllowedIsRefused(t *testing.T) {
	for _, result := range []string{"", "result: findings\n"} {
		_, err := definition.Parse([]byte(result + "policy:\n  allow: [\"/**/\"]\n"))
		if err == nil || !strings.Contains(err.Error(), `"/**/"`) {
			t.Errorf("%q: err = %v; want a refusal naming the pattern", result, err)
		}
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

// Scenario: A broad pattern opens what it matches (spec sandbox-definition): no name is held
// back from a pattern that matches it, whether readable, writable or allowed.
func TestBroadPatternOpensWhatItMatches(t *testing.T) {
	for _, tc := range []struct {
		patterns string
		path     string
		want     bool
	}{
		{`["*.md"]`, "internal/CLAUDE.md", true},
		{`["*.md"]`, "internal/README.md", true},
		{`["/.github/"]`, ".github/workflows/ci.yaml", true},
		{`["*.mod"]`, "go.mod", true},
		{`["/internal/"]`, "internal/.mcp.json", true},
		{`["*.md"]`, "go.mod", false},
		{`["/CLAUDE.md", "!/CLAUDE.md"]`, "CLAUDE.md", false},
	} {
		t.Run(tc.patterns+" "+tc.path, func(t *testing.T) {
			d, err := definition.Parse([]byte("permissions:\n  readable: " + tc.patterns +
				"\n  writable: " + tc.patterns + "\npolicy:\n  allow: " + tc.patterns + "\n"))
			if err != nil {
				t.Fatal(err)
			}
			for name, got := range map[string]bool{
				"Readable": d.Readable(tc.path), "Writable": d.Writable(tc.path), "Allowed": d.Allowed(tc.path),
			} {
				if got != tc.want {
					t.Errorf("%s(%q) = %v, want %v", name, tc.path, got, tc.want)
				}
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
		{"unknown", definition.Private, false}, // a proxy that isn't known can't be checked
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

// Case (spec review-step, "A review hands back findings"): a result other than findings is refused, so that a
// misspelt one isn't taken for a patch.
func TestUnknownResult(t *testing.T) {
	if _, err := definition.Parse([]byte("result: finding\n")); err == nil || !strings.Contains(err.Error(), `"finding"`) {
		t.Errorf("error = %v, want one that names the result", err)
	}
}

// Scenario: A definition with a result that is none of the kinds (spec agent-sandbox, task 2.6): it is refused, and the message
// names the kinds there are; the three there are can be named.
func TestResultsThereAre(t *testing.T) {
	_, err := definition.Parse([]byte("result: patch\n"))
	if err == nil || !strings.Contains(err.Error(), "findings, answer, tasks") {
		t.Errorf("error = %v, want one that names findings, answer and tasks", err)
	}
	for _, kind := range []string{"findings", "answer", "tasks"} {
		if d, err := definition.Parse([]byte("result: " + kind + "\n")); err != nil || d.Result != kind {
			t.Errorf("result %s: %+v, %v", kind, d, err)
		}
	}
}

// Scenario: A definition with checks that can't be used (spec step-checks), a case for each fault.
func TestChecksThatCannotBeUsed(t *testing.T) {
	cases := map[string]struct{ yaml, want string }{
		"unknown collector": {"checks: {collect: {coverage: {}}}", "coverage"},
		"unknown parameter": {"checks: {collect: {lines: {of: [\"/a\"], by: 1}}}", `"by"`},
		"no of":             {"checks: {collect: {lines: {}}}", "of must be"},
		"not CEL":           {"checks: {rules: [{rule: \"before.lines.all(\", message: m}]}", "not usable"},
		"not a bool":        {"checks: {rules: [{rule: \"1 + 1\", message: m}]}", "not a bool"},
		"no message":        {"checks: {rules: [{rule: \"true\"}]}", "no message"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := definition.Parse([]byte(c.yaml))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Parse = %v, want an error with %q", err, c.want)
			}
		})
	}
}

// Scenario: A step without checks (spec step-checks).
func TestDefinitionWithoutChecks(t *testing.T) {
	d, err := definition.Parse([]byte("policy: {allow: [\"/a\"]}"))
	if err != nil || len(d.Checks.Rules) != 0 {
		t.Errorf("Parse = %v, %v", d, err)
	}
}

// Scenario: A level that doesn't exist (spec agent-sandbox): the error has the word and the levels there are.
func TestUnknownEffort(t *testing.T) {
	_, err := definition.Parse([]byte("effort: hgih\n"))
	if err == nil {
		t.Fatal("effort hgih was accepted")
	}
	for _, want := range []string{"hgih", "low", "medium", "high", "xhigh", "max"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
	for _, level := range definition.Efforts {
		if d, err := definition.Parse([]byte("effort: " + level + "\n")); err != nil || d.Effort != level {
			t.Errorf("effort %s: %q, %v", level, d.Effort, err)
		}
	}
}

// Scenario: The two definitions (spec fix-step), in each sandbox.
func TestFixAndImplementDefinitions(t *testing.T) {
	for _, sandbox := range []string{"", "rust"} {
		read := func(step string) definition.Definition {
			file, err := definition.File(step, sandbox)
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile("../../config/sandbox/" + file)
			if err != nil {
				t.Fatal(err)
			}
			d, err := definition.Parse(data)
			if err != nil {
				t.Fatalf("%s: %v", file, err)
			}
			return d
		}
		fix, implement := read(definition.Fix), read(definition.Implement)
		if fix.Instructions == "" || fix.Instructions == implement.Instructions {
			t.Errorf("sandbox %q: fix's instructions are %q, want its own", sandbox, fix.Instructions)
		}
		if !fix.Answers {
			t.Errorf("sandbox %q: fix doesn't ask for answers to the threads", sandbox)
		}
		// Only implement's agent gets the tests' result by itself (spec implement-step), and in the sandbox rust it gets none.
		if len(fix.TestFolders) != 0 || (len(implement.TestFolders) == 0) != (sandbox == "rust") {
			t.Errorf("sandbox %q: fix's test folders are %q and implement's %q", sandbox, fix.TestFolders, implement.TestFolders)
		}
		fix.Instructions, implement.Instructions, fix.Answers, implement.TestFolders = "", "", false, nil
		if !reflect.DeepEqual(fix, implement) {
			t.Errorf("sandbox %q: fix is %+v, implement is %+v; want the same openings, policy, image, packages and the rest", sandbox, fix, implement)
		}
	}
}

// Case (spec implement-step, "The sandbox rust opens a Rust repository's files"): what the definition opens for reading and
// for change, and that the policy allows what the agent can change.
func TestTheRustSandboxOpensARustRepositorysFiles(t *testing.T) {
	data, err := os.ReadFile("../../config/sandbox/implement-rust.yaml")
	if err != nil {
		t.Fatal(err)
	}
	d, err := definition.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if d.ImageFile() != "agent-image-rust" || d.Packages != definition.Cargo {
		t.Errorf("image %q, packages %q", d.ImageFile(), d.Packages)
	}
	change := []string{"crates/app/Cargo.toml", "crates/app/src/lib.rs", "dialekt/src/lib.rs", "tests/a.rs", "README.md", "release/version", "docs/a.md"}
	read := []string{"FACTORY.md", "Cargo.toml", "Cargo.lock", "rust-toolchain.toml", "rustfmt.toml", ".cargo/config.toml", "vendor/a/Cargo.toml",
		"openspec/specs/a/spec.md", ".github/workflows/ci.yaml"}
	none := []string{"CLAUDE.md", "deny.toml", "release/main.go", "docs/a/b.md", "scripts/a.sh", "internal/a.go", "go.mod"}
	for _, f := range change {
		if !d.Writable(f) || !d.Allowed(f) {
			t.Errorf("%s: writable %t, allowed %t, want both", f, d.Writable(f), d.Allowed(f))
		}
	}
	for _, f := range read {
		if !d.Readable(f) || d.Writable(f) || d.Allowed(f) {
			t.Errorf("%s: readable %t, writable %t, allowed %t, want readable only", f, d.Readable(f), d.Writable(f), d.Allowed(f))
		}
	}
	for _, f := range none {
		if d.Readable(f) || d.Writable(f) || d.Allowed(f) {
			t.Errorf("%s is open", f)
		}
	}
}

// Case (spec step-artifacts, "The Rust packages a commit needs come with it"): a definition asks for Cargo's packages with
// packages: cargo, and for no other kind.
func TestADefinitionAsksForCargoPackages(t *testing.T) {
	if d, err := definition.Parse([]byte("instructions: x\npackages: cargo\n")); err != nil || d.Packages != definition.Cargo {
		t.Errorf("got %q, %v", d.Packages, err)
	}
	if d, err := definition.Parse([]byte("instructions: x\n")); err != nil || d.Packages != "" {
		t.Errorf("a definition that doesn't ask got %q, %v", d.Packages, err)
	}
	if _, err := definition.Parse([]byte("instructions: x\npackages: npm\n")); err == nil {
		t.Error("packages: npm was accepted")
	}
}

// Scenario: The two definitions (spec fix-step): the instructions of fix, word for word.
func TestFixInstructions(t *testing.T) {
	data, err := os.ReadFile("../../config/sandbox/fix.yaml")
	if err != nil {
		t.Fatal(err)
	}
	d, err := definition.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	const want = "The Change below is already built in this repository, and something is wrong with it. Put right what is said about it after the Change, and have tests that show it.\n" +
		"\n" +
		"You are told the open threads of the reviewers, each with an ID. Hand back, in the form you are asked for, your report and an answer for each of them, by its ID:\n" +
		"\n" +
		"- `fixed`: your change puts right what the thread says, and a test shows it. Say what you changed.\n" +
		"- `person`: a person has to decide. Use it for a finding that you think is wrong, and for one that asks for something other than the Change that was approved: do not change code for either. Say why.\n" +
		"\n" +
		"A thread is resolved when you say `fixed`, so say it only when it is. A fault that is still there comes back as a new thread. Answer every thread you were told, and none that you weren't.\n"
	if d.Instructions != want {
		t.Errorf("instructions = %q, want %q", d.Instructions, want)
	}
	// Scenario: The agent is told how to answer (spec fix-step): when a thread is fixed, and when it is for a person.
	for _, told := range []string{"`fixed`", "`person`", "asks for something other than the Change that was approved", "you think is wrong"} {
		if !strings.Contains(d.Instructions, told) {
			t.Errorf("the instructions lack %q: %s", told, d.Instructions)
		}
	}
}

// Scenario: Open and closed sub-issues (spec agent-sandbox): a definition can ask for the sub-issues, and doesn't by default.
func TestADefinitionCanAskForSubIssues(t *testing.T) {
	d, err := definition.Parse([]byte("sub-issues: true\nresult: tasks\n"))
	if err != nil || !d.SubIssues || d.Result != definition.Tasks {
		t.Errorf("definition = %+v, %v", d, err)
	}
	if d, err := definition.Parse([]byte("instructions: x\n")); err != nil || d.SubIssues {
		t.Errorf("definition = %+v, %v; want no sub-issues", d, err)
	}
}

// Scenario: What the agent is held to (spec step-result): propose and record ask for the texts of their pull request, and a
// definition that asks for them with another result or with answers is refused.
func TestPullRequestTexts(t *testing.T) {
	for _, step := range []string{"propose", "record"} {
		data, err := os.ReadFile("../../config/sandbox/" + step + ".yaml")
		if err != nil {
			t.Fatal(err)
		}
		if d, err := definition.Parse(data); err != nil || !d.PullRequest {
			t.Errorf("%s: pull-request = %v, %v; want it asked for", step, d.PullRequest, err)
		}
	}
	for name, text := range map[string]string{"findings": "result: findings\n", "answers": "answers: true\n"} {
		if _, err := definition.Parse([]byte("pull-request: true\n" + text)); err == nil {
			t.Errorf("a definition with pull-request and %s is accepted", name)
		}
	}
}

// Case (spec agent-sandbox, "The Go tests run when the agent says that it is done"): a definition names the folders whose tests run.
func TestTestFolders(t *testing.T) {
	d, err := definition.Parse([]byte("test-folders: [\"/\", \"/build/\"]\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(d.TestDirs(), " "); got != ". build" {
		t.Errorf("TestDirs = %q", got)
	}
	for _, bad := range []string{"build", "/../x/", "/a b/", "/*/", "/.git/", "//", "/a;b/"} {
		if _, err := definition.Parse([]byte("test-folders: [\"" + bad + "\"]\n")); err == nil {
			t.Errorf("%q is accepted", bad)
		}
	}
	if d, err := definition.Parse([]byte("instructions: x\n")); err != nil || len(d.TestDirs()) != 0 {
		t.Errorf("a definition without folders has %v, %v", d.TestDirs(), err)
	}
}

// Scenario: A definition that names its image (spec sandbox-definition).
func TestADefinitionNamesItsImage(t *testing.T) {
	d, err := definition.Parse([]byte("instructions: x\nimage: agent-image-other\n"))
	if err != nil || d.ImageFile() != "agent-image-other" {
		t.Errorf("got %q, %v; want agent-image-other", d.ImageFile(), err)
	}
}

// Scenario: A definition that names no image (spec sandbox-definition).
func TestADefinitionThatNamesNoImageGetsTheDefault(t *testing.T) {
	d, err := definition.Parse([]byte("instructions: x\n"))
	if err != nil || d.ImageFile() != "agent-image" {
		t.Errorf("got %q, %v; want agent-image", d.ImageFile(), err)
	}
}

// Scenario: An image that isn't there (spec sandbox-definition): an image named like a path is refused.
func TestAnImageThatIsAPathIsRefused(t *testing.T) {
	for _, image := range []string{"../agent-image", "/etc/passwd", "a/b", "Agent"} {
		if _, err := definition.Parse([]byte("instructions: x\nimage: \"" + image + "\"\n")); err == nil {
			t.Errorf("the image %q was accepted", image)
		}
	}
}

// Scenario: A step in a sandbox (spec sandbox-definition): the file of the definition.
func TestTheFileOfAStepInASandbox(t *testing.T) {
	for sandbox, want := range map[string]string{"": "implement.yaml", "rust": "implement-rust.yaml"} {
		if got, err := definition.File("implement", sandbox); err != nil || got != want {
			t.Errorf("sandbox %q: got %q, %v; want %q", sandbox, got, err, want)
		}
	}
}

// Scenario: A sandbox that has no definition (spec sandbox-definition): a sandbox named like a path is refused.
func TestASandboxThatIsAPathIsRefused(t *testing.T) {
	for _, sandbox := range []string{"../rust", "/rust", "a/b", "Rust", "rust.yaml"} {
		if got, err := definition.File("implement", sandbox); err == nil {
			t.Errorf("the sandbox %q gave %q", sandbox, got)
		}
	}
}

// Scenario: A reviewer's two definitions (spec agent-sandbox): each reviewer's definition for the sandbox rust differs
// from its definition for none only in the image and the packages.
func TestAReviewersTwoDefinitions(t *testing.T) {
	for _, step := range []string{"review", "review-general", "review-with-history"} {
		read := func(file string) definition.Definition {
			data, err := os.ReadFile("../../config/sandbox/" + file)
			if err != nil {
				t.Fatal(err)
			}
			d, err := definition.Parse(data)
			if err != nil {
				t.Fatalf("%s: %v", file, err)
			}
			return d
		}
		plain, rust := read(step+".yaml"), read(step+"-rust.yaml")
		if plain.ImageFile() != definition.DefaultImage || plain.Packages != "" {
			t.Errorf("%s: image %q, packages %q, want the defaults", step, plain.ImageFile(), plain.Packages)
		}
		if rust.ImageFile() != "agent-image-rust" || rust.Packages != definition.Cargo {
			t.Errorf("%s in rust: image %q, packages %q", step, rust.ImageFile(), rust.Packages)
		}
		rust.Image, rust.Packages = plain.Image, plain.Packages
		if !reflect.DeepEqual(plain, rust) {
			t.Errorf("%s: the definitions differ in more than the image and the packages:\n%+v\n%+v", step, plain, rust)
		}
		if file, err := definition.File(step, "rust"); err != nil || file != step+"-rust.yaml" {
			t.Errorf("%s: File gave %q, %v", step, file, err)
		}
	}
}
