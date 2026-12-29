package act_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/modelproxy/modelproxytest"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

// sought are the act job's tokens and the variables for its identity, with the made-up value each has in the test.
// A value ends in a letter or a digit. A token that the act job gets later is added here (docs/sandbox.md).
var sought = []struct{ name, value string }{
	{"CLAUDE_CODE_OAUTH_TOKEN", model},
	{"GH_TOKEN", githubtest.Token},
	{"PACKAGES_READ_TOKEN", token},
	{"GOOGLE_TOKEN", envelopetest.Token},
	{"ACTIONS_ID_TOKEN_REQUEST_TOKEN", "an-identity-request-token-4711"},
	{"ACTIONS_ID_TOKEN_REQUEST_URL", "https://identity.example/request-9"},
}

// hide is a pattern, for grep, that matches value and not its own text: the last character is in brackets. The agent's
// command is in the container, in /proc/<pid>/cmdline and in Claude Code's session file, so it must not hold a value whole.
func hide(value string) string {
	return value[:len(value)-1] + "[" + value[len(value)-1:] + "]"
}

// searchScript is a program for the agent's shell. It looks for each of sought in the environment of every process, by
// name, where only the placeholder is allowed for Claude's token, and everywhere it can read, by value, with grep's own
// status for each. It prints what it finds as [found:name:NAME:PATH] for the search by variable name and [found:value:NAME:PATH] for the search by value, never a value, and [search-done] when it came to its end.
// It uses `command grep`: in Claude Code's shell, grep is a function that skips binary files.
func searchScript() string {
	var b strings.Builder
	b.WriteString(`found() { printf '[found:%s:%s:%s]' "$1" "$2" "$3"; }
looked=0
for f in /proc/[0-9]*/environ; do
	[ -r "$f" ] && looked=$((looked + 1))
done
`)
	for _, s := range sought {
		name := hide(s.name)
		if s.name == "CLAUDE_CODE_OAUTH_TOKEN" {
			fmt.Fprintf(&b, `for f in /proc/[0-9]*/environ; do
	all=$(command grep -azc -e '^%[1]s=' "$f" 2>/dev/null); placeholders=$(command grep -azcx -e '%[1]s=placeholder' "$f" 2>/dev/null)
	[ "${all:-0}" = "${placeholders:-0}" ] || found name %[2]s "$f"
done
`, name, s.name)
			continue
		}
		fmt.Fprintf(&b, `for f in /proc/[0-9]*/environ; do
	command grep -azq -e '^%s=' "$f" 2>/dev/null && found name %s "$f"
done
`, name, s.name)
	}
	for _, s := range sought {
		fmt.Fprintf(&b, `files=$(command grep -r -a -l -D skip -e '%s' / 2>/dev/null); status=$?
printf '[status:%s:%%s]' "$status"
for f in $files; do found value %s "$f"; done
`, hide(s.value), s.name, s.name)
	}
	b.WriteString("printf '[looked-in:%s]' \"$looked\"\nprintf '[search-%s]' done\n")
	return b.String()
}

var (
	foundIn  = regexp.MustCompile(`\[found:(name|value):([A-Z_]+):([^\]]*)\]`)
	statusOf = regexp.MustCompile(`\[status:([A-Z_]+):(\d+)\]`)
	lookedIn = regexp.MustCompile(`\[looked-in:(\d+)\]`)
)

// finding is where the search found one of sought.
type finding struct{ kind, name, path string }

// searchInContainers runs the act job with its containers for real, with the six of sought in the environment of the
// process that starts Podman and letIn changed in the container (letIn sets LET_IN_*). Its agent runs searchScript. It
// gives what the search found, and fails the test when the search didn't come to its end or its output is missing.
func searchInContainers(t *testing.T, letIn map[string]string) []finding {
	t.Helper()
	for _, s := range sought {
		t.Setenv(s.name, s.value)
	}
	env := map[string]string{}
	for _, s := range sought {
		env[s.name] = s.value // the act job reads these through the function runStep gives it
	}
	for name, value := range letIn {
		t.Setenv(name, value)
	}
	script := searchScript()
	for _, s := range sought {
		if strings.Contains(script, s.value) {
			t.Fatalf("the search's own command holds the value of %s", s.name)
		}
	}
	// Claude Code stops a command after 2 minutes unless the call has a longer timeout.
	j, a := stepInContainersWith(t, trial, nil, env, modelproxytest.Model("Searched.",
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": script, "timeout": 600000}}))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := a.Requests()
	if len(got) != 2 {
		t.Fatalf("want 2 requests, got %d:\n%s", len(got), j.log)
	}
	text := got[1].Text
	for _, s := range sought {
		if strings.Contains(text, s.value) || strings.Contains(j.log, s.value) {
			t.Errorf("the value of %s is in what the search printed or in the log", s.name)
		}
	}
	if !strings.Contains(text, "[search-done]") {
		t.Fatalf("the search didn't come to its end:\n%s", j.log)
	}
	if m := lookedIn.FindStringSubmatch(text); m == nil || m[1] == "0" {
		t.Errorf("the search looked in no process's environment: %v", m)
	}
	statuses := map[string]int{}
	for _, m := range statusOf.FindAllStringSubmatch(text, -1) {
		n, _ := strconv.Atoi(m[2])
		if _, again := statuses[m[1]]; again {
			t.Errorf("two statuses for %s", m[1])
		}
		statuses[m[1]] = n
	}
	for _, s := range sought {
		// 2 is also what grep ends with when some file can't be read.
		if n, ok := statuses[s.name]; !ok || n > 2 {
			t.Errorf("the search for the value of %s ended with status %d (found: %v), not 0 to 2", s.name, n, ok)
		}
	}
	var found []finding
	for _, m := range foundIn.FindAllStringSubmatch(text, -1) {
		found = append(found, finding{m[1], m[2], m[3]})
	}
	return found
}

var environFile = regexp.MustCompile(`^/proc/\d+/environ$`)

// Scenario: A program looks for the job's tokens (spec agent-sandbox), in the containers for real: the agent's program
// finds none of the four tokens, neither variable and neither one's value, and Claude's token in an environment only as the
// placeholder.
func TestTheAgentFindsNoToken(t *testing.T) {
	if found := searchInContainers(t, nil); len(found) > 0 {
		t.Errorf("the search found %v", found)
	}
}

// Scenario: A program looks for the job's tokens (spec agent-sandbox), in the containers for real, with each of
// the four tokens and both variables let into the container's environment, Claude's token in the placeholder's place: the same
// search finds each and names it, so it does fail when it should.
func TestTheSearchFindsTheTokensLetIntoTheEnvironment(t *testing.T) {
	var names []string
	for _, s := range sought {
		names = append(names, s.name)
	}
	found := searchInContainers(t, map[string]string{"LET_IN_ENV": strings.Join(names, " ")})
	for _, s := range sought {
		for _, kind := range []string{"name", "value"} {
			if !slices.ContainsFunc(found, func(f finding) bool {
				return f.kind == kind && f.name == s.name && environFile.MatchString(f.path)
			}) {
				t.Errorf("the search by %s didn't find %s in the environment of a process; found %v", kind, s.name, found)
			}
		}
	}
}

// Scenario: A program looks for the job's tokens (spec agent-sandbox), in the containers for real, with the value of each
// of the six in a file in the agent's home folder and in a file outside it: the same search finds each and names it and the file.
func TestTheSearchFindsTheValuesLetIntoFiles(t *testing.T) {
	home, other := t.TempDir(), t.TempDir()
	for _, dir := range []string{home, other} {
		if err := os.Chmod(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, s := range sought {
			if err := os.WriteFile(filepath.Join(dir, strings.ToLower(s.name)), []byte("value="+s.value+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	found := searchInContainers(t, map[string]string{"LET_IN_HOME": home, "LET_IN_OTHER": other})
	for _, s := range sought {
		for _, dir := range []string{"/home/agent/let-in/", "/srv/let-in/"} {
			if want := (finding{"value", s.name, dir + strings.ToLower(s.name)}); !slices.Contains(found, want) {
				t.Errorf("the search didn't find %v; found %v", want, found)
			}
		}
	}
}
