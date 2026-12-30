package signedtask_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/signedtask"
)

// ghStandIn knows the signed copies of acme/lamps#7, and that no other Task has one. Like gh, it verifies only when
// the file holds the address and the flags name the repository, the kind of copy and who may have signed it.
const ghStandIn = `#!/bin/sh
refuse() { echo "$1" >&2; exit 1; }
address=$(printf '%s' 'acme/lamps#7' | sha256sum | cut -d' ' -f1)
if [ "$1" = api ]; then
	[ -z "$GH_REFUSAL" ] || refuse "$GH_REFUSAL"
	[ "$*" = "api repos/acme/lamps/attestations/sha256:$address" ] || refuse "gh: Not Found (HTTP 404)"
	exit
fi
[ "$1 $2 $(cat "$3")" = "attestation verify acme/lamps#7" ] || refuse "unexpected call: $*"
shift 3
[ "$*" = "--repo acme/lamps --predicate-type https://github.com/tunnel49/loom/task-approval/v1 --cert-identity https://github.com/tunnel49/loom/.github/workflows/approve-task.yaml@refs/heads/main --limit 1000 --format json" ] ||
	refuse "unexpected flags: $*"
[ -z "$GH_UNVERIFIED" ] || refuse "$GH_UNVERIFIED"
cat "$GH_COPIES"
`

type signed struct {
	Task       string `json:"task"`
	Title      string `json:"title"`
	Text       string `json:"text"`
	ApprovedBy string `json:"approvedBy"`
	Role       string `json:"role"`
	ApprovedAt string `json:"approvedAt"`
}

// get runs the action's command for acme/lamps#<number>, where #7 has the given copies.
func get(t *testing.T, number string, copies ...any) (text, outputs, log string, code int) {
	t.Helper()
	type result struct {
		VerificationResult any `json:"verificationResult"`
	}
	results := []result{}
	for _, c := range copies {
		results = append(results, result{map[string]any{"statement": map[string]any{"predicate": c}}})
	}
	data, err := json.Marshal(results)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, content := range map[string][]byte{"gh": []byte(ghStandIn), "copies": data} {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GH_COPIES", filepath.Join(dir, "copies"))
	env := map[string]string{
		"REPOSITORY": "acme/lamps", "NUMBER": number,
		"RUNNER_TEMP": dir, "GITHUB_OUTPUT": filepath.Join(dir, "outputs"),
	}
	var out bytes.Buffer
	code = signedtask.Main(func(name string) string { return env[name] }, &out)
	if written, err := os.ReadFile(env["GITHUB_OUTPUT"]); err == nil {
		outputs = string(written)
		path, _, _ := strings.Cut(strings.TrimPrefix(outputs, "file="), "\n")
		file, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text = string(file)
	}
	return text, outputs, out.String(), code
}

func TestTheNewestCopyThatCountsIsGiven(t *testing.T) {
	const task = "acme/lamps#7"
	text, outputs, log, code := get(t, "7",
		signed{task, "Dim a lamp", "Second.\r\n\n100 %\n", "ada", "maintain", "2026-12-29T12:00:00Z"},
		signed{task, "Dim it", "Third, by somebody who doesn't count.", "bo", "write", "2026-12-29T13:00:00Z"},
		signed{task, "Dim it", "Fourth, by an App.", "helper[bot]", "app", "2026-12-29T14:00:00Z"},
		signed{task, "Dim", "First.", "ada", "admin", "2026-12-29T11:00:00Z"},
		signed{"acme/lamps#8", "Another", "Another Task.", "ada", "admin", "2026-12-29T15:00:00Z"},
	)
	if code != 0 || text != "Second.\r\n\n100 %\n" || !strings.HasSuffix(outputs, "\ntitle=Dim a lamp\n") {
		t.Errorf("exit %d, text %q, outputs %q, log:\n%s", code, text, outputs, log)
	}
	if !strings.Contains(log, "approved by ada (maintain) at 2026-12-29T12:00:00Z") {
		t.Errorf("the log doesn't say who approved:\n%s", log)
	}
}

func TestWithoutACopyThatCountsItFailsAndSaysWhy(t *testing.T) {
	byWriter := signed{"acme/lamps#7", "Dim", "First.", "bo", "write", "2026-12-29T11:00:00Z"}
	for name, c := range map[string]struct {
		number, refusal, unverified, want string
	}{
		"nothing is signed":            {number: "9", want: "acme/lamps#9 isn't signed: nobody has approved it yet"},
		"nobody who counts":            {number: "7", want: "acme/lamps#7 is signed, but nobody whose approval counts"},
		"GitHub doesn't answer":        {number: "7", refusal: "gh: Bad gateway (HTTP 502)", want: "Bad gateway (HTTP 502)"},
		"signed by something else":     {number: "7", unverified: "expected SAN value to match", want: "expected SAN value to match"},
		"a number that isn't a Task's": {number: "7/../8", want: "aren't a repository and a Task's number"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("GH_REFUSAL", c.refusal)
			t.Setenv("GH_UNVERIFIED", c.unverified)
			_, outputs, log, code := get(t, c.number, byWriter)
			if code != 1 || outputs != "" || !strings.HasPrefix(log, "::error::") || !strings.Contains(log, c.want) {
				t.Errorf("exit %d, outputs %q, log %q; want an error with %q", code, outputs, log, c.want)
			}
		})
	}
}

func TestATitleWithTwoLinesIsRefused(t *testing.T) {
	_, outputs, log, code := get(t, "7", signed{"acme/lamps#7", "Dim\nfile=other", "Text.", "ada", "admin", "2026-12-29T11:00:00Z"})
	if code != 1 || outputs != "" || !strings.Contains(log, "more than one line") {
		t.Errorf("exit %d, outputs %q, log %q", code, outputs, log)
	}
}

func TestWhatCantBeWrittenOrReadIsTold(t *testing.T) {
	get(t, "7") // puts the stand-in for gh on the PATH
	copies := filepath.Join(t.TempDir(), "copies")
	t.Setenv("GH_COPIES", copies)
	for name, c := range map[string]struct{ temp, outputs, copies string }{
		"RUNNER_TEMP": {temp: "/nowhere", outputs: filepath.Join(t.TempDir(), "outputs")},
		"GITHUB_OUTPUT": {temp: t.TempDir(), outputs: "/nowhere/outputs", copies: `[{"verificationResult": {"statement": {"predicate":
			{"task": "acme/lamps#7", "role": "admin", "approvedAt": "2026-12-29T11:00:00Z"}}}}]`},
		"gh's answer": {temp: t.TempDir(), outputs: filepath.Join(t.TempDir(), "outputs"), copies: "none"},
	} {
		if err := os.WriteFile(copies, []byte(c.copies), 0o644); err != nil {
			t.Fatal(err)
		}
		env := map[string]string{"REPOSITORY": "acme/lamps", "NUMBER": "7", "RUNNER_TEMP": c.temp, "GITHUB_OUTPUT": c.outputs}
		var out bytes.Buffer
		if code := signedtask.Main(func(name string) string { return env[name] }, &out); code != 1 || !strings.Contains(out.String(), "::error::") {
			t.Errorf("%s: exit %d, log %q", name, code, out.String())
		}
	}
}

// A Task's change stands in an artifact of its own, and the copy holds it whole.
func TestChange(t *testing.T) {
	copyWith := func(change any) map[string]any {
		return map[string]any{"task": "acme/lamps#7", "title": "Dim a lamp", "text": "Why.", "change": change,
			"approvedBy": "ada", "role": "admin", "approvedAt": "2026-12-29T11:00:00Z"}
	}
	_, outputs, log, code := get(t, "7", copyWith(map[string]any{"text": "`lamps.feature`\r\n", "checksum": "c0"}))
	_, rest, _ := strings.Cut(outputs, "\nchange=")
	path, _, _ := strings.Cut(rest, "\n")
	if change, err := os.ReadFile(path); code != 0 || err != nil || string(change) != "`lamps.feature`\r\n" {
		t.Errorf("exit code %d, change %q (%v), outputs:\n%s\n%s", code, change, err, outputs, log)
	}

	if _, outputs, log, code := get(t, "7", copyWith(nil)); code != 0 || !strings.Contains(outputs, "\nchange=\n") {
		t.Errorf("without a change: exit code %d, outputs:\n%s\n%s", code, outputs, log)
	}
}
