package signedbuilds_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/signedbuilds"
)

const loom = "../.."

// Stand-ins for what GitHub answers for a repository's catalogue, besides its content.
const (
	refused = "\x00refused" // 403
	dropped = "\x00dropped" // the connection ends without an answer
	link    = "\x00link"    // a symbolic link, and no file
)

// catalogs is a stand-in for GitHub: the content of catalog-info.yaml on main by repository, and 404 for the others. It
// answers only for ref=main, and counts its requests.
type catalogs struct {
	url      string
	requests *int
}

func newCatalogs(t *testing.T, files map[string]string) catalogs {
	t.Helper()
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		repository, ok := strings.CutPrefix(r.URL.Path, "/repos/tunnel49/")
		repository, ok2 := strings.CutSuffix(repository, "/contents/catalog-info.yaml")
		content, found := files[repository]
		if !ok || !ok2 || r.URL.Query().Get("ref") != "main" || r.Header.Get("Authorization") != "Bearer token" || !found {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"Not Found"}`))
			return
		}
		switch content {
		case refused:
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"rate limit exceeded"}`))
		case dropped:
			conn, _, _ := w.(http.Hijacker).Hijack()
			_ = conn.Close()
		case link:
			_, _ = w.Write([]byte(`{"type":"symlink","target":"elsewhere.yaml"}`))
		default:
			_ = json.NewEncoder(w).Encode(map[string]string{"type": "file", "encoding": "base64",
				"content": base64.StdEncoding.EncodeToString([]byte(content))})
		}
	}))
	t.Cleanup(server.Close)
	return catalogs{server.URL, &requests}
}

// catalog is the catalogue of repository, with the label's line if it isn't empty.
func catalog(repository, labels string) string {
	return "apiVersion: backstage.io/v1alpha1\nkind: Location\nmetadata:\n  name: " + repository + "\n" + labels
}

func labelled(repository string) string {
	return catalog(repository, "  labels:\n    tunnel49.net/unsigned-tasks: allowed\n")
}

// decide runs the command for work, a Step or a Flow, and gives its outputs, what it printed and its exit code.
func (c catalogs) decide(t *testing.T, work, repository string) (outputs, printed string, code int) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "outputs")
	env := map[string]string{"WORK": work, "REPOSITORY": repository, "GITHUB_OUTPUT": file, "GITHUB_API_URL": c.url, "GH_TOKEN": "token"}
	var out bytes.Buffer
	code = signedbuilds.Main(func(k string) string { return env[k] }, &out)
	data, err := os.ReadFile(file)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(data), out.String(), code
}

const prefix = "Tasks in tunnel49/dialekt need a signed approval: "

// Scenario: The label allows it (spec signed-builds), for a flow and for a Step.
func TestTheLabelAllowsIt(t *testing.T) {
	c := newCatalogs(t, map[string]string{"loom-e2e": labelled("loom-e2e")})
	for _, work := range []string{"build", "fix", "review", "task", "implement", "review-two"} {
		if got, printed, code := c.decide(t, work, "loom-e2e"); got != "needed=false\n" || code != 0 || printed != "" {
			t.Errorf("%s: %q, exit code %d, %q; want no signature and no reason", work, got, code, printed)
		}
	}
}

// Scenario: The label has another value (spec signed-builds).
// Scenario: There is no label (spec signed-builds).
// Scenario: There is no catalogue (spec signed-builds).
// Scenario: The catalogue of another repository (spec signed-builds).
// Scenario: Each reason (spec signed-builds), with the words of the proposal.
// Scenario: The Task is approved (spec signed-builds): the page says the reason whether or not a copy exists, and the job goes on.
func TestEachReason(t *testing.T) {
	label := func(v string) string {
		return catalog("dialekt", "  labels:\n    tunnel49.net/unsigned-tasks: "+v+"\n")
	}
	for _, c := range []struct{ name, file, want string }{
		{"no file", "", "::notice::" + prefix + "it has no catalog-info.yaml on main"},
		{"another kind", strings.Replace(labelled("dialekt"), "Location", "Component", 1), "::notice::" + prefix + "its catalog-info.yaml on main isn't a Location named dialekt"},
		{"another name", labelled("loom-e2e"), "::notice::" + prefix + "its catalog-info.yaml on main isn't a Location named dialekt"},
		{"another case", labelled("Dialekt"), "::notice::" + prefix + "its catalog-info.yaml on main isn't a Location named dialekt"},
		{"no labels", catalog("dialekt", ""), "::notice::" + prefix + "its catalog-info.yaml on main has no label tunnel49.net/unsigned-tasks"},
		{"other labels", catalog("dialekt", "  labels:\n    other: allowed\n"), "::notice::" + prefix + "its catalog-info.yaml on main has no label tunnel49.net/unsigned-tasks"},
		{"no", label("no"), `::notice::` + prefix + `the label tunnel49.net/unsigned-tasks in its catalog-info.yaml on main is "no" and not "allowed"`},
		{"Allowed", label("Allowed"), `::notice::` + prefix + `the label tunnel49.net/unsigned-tasks in its catalog-info.yaml on main is "Allowed" and not "allowed"`},
		{"true", label("true"), `::notice::` + prefix + `the label tunnel49.net/unsigned-tasks in its catalog-info.yaml on main is "true" and not "allowed"`},
		{"empty", label(`""`), `::notice::` + prefix + `the label tunnel49.net/unsigned-tasks in its catalog-info.yaml on main is "" and not "allowed"`},
	} {
		files := map[string]string{"dialekt": c.file}
		if c.name == "no file" {
			files = nil
		}
		for _, work := range []string{"build", "implement"} {
			got, printed, code := newCatalogs(t, files).decide(t, work, "dialekt")
			if got != "needed=true\n" || code != 0 || printed != c.want+"\n" {
				t.Errorf("%s, %s: %q, exit code %d, %q; want %q", c.name, work, got, code, printed, c.want)
			}
		}
	}
	// A repository that isn't dialekt, in another spelling.
	cat := newCatalogs(t, map[string]string{"new": labelled("loom-e2e"), "Loom-e2e": labelled("loom-e2e"), "loom-e2e": labelled("loom-e2e")})
	for _, repository := range []string{"new", "Loom-e2e", "loom_e2e", "loom-e2e ", ""} {
		if got, _, code := cat.decide(t, "build", repository); got != "needed=true\n" || code != 0 {
			t.Errorf("%q: %q, exit code %d, want a signature", repository, got, code)
		}
	}
}

// Scenario: The commit has another catalogue than main (spec signed-builds): only main's catalogue is asked for, and what it
// says counts, whatever a commit has.
func TestOnlyMainCounts(t *testing.T) {
	onMain := newCatalogs(t, map[string]string{"dialekt": catalog("dialekt", "")}) // the stand-in answers only for ref=main
	if got, _, _ := onMain.decide(t, "review", "dialekt"); got != "needed=true\n" {
		t.Errorf("without the label on main: %q", got)
	}
	onMain = newCatalogs(t, map[string]string{"dialekt": labelled("dialekt")})
	if got, _, _ := onMain.decide(t, "review", "dialekt"); got != "needed=false\n" {
		t.Errorf("with the label on main: %q", got)
	}
}

// Scenario: The label is taken back (spec signed-builds): the catalogue is read at each run.
func TestTheLabelIsTakenBack(t *testing.T) {
	files := map[string]string{"loom-e2e": labelled("loom-e2e")}
	c := newCatalogs(t, files)
	if got, _, _ := c.decide(t, "implement", "loom-e2e"); got != "needed=false\n" {
		t.Fatalf("with the label: %q", got)
	}
	files["loom-e2e"] = catalog("loom-e2e", "")
	if got, _, _ := c.decide(t, "implement", "loom-e2e"); got != "needed=true\n" {
		t.Errorf("without the label: %q", got)
	}
}

// Scenario: Unreadable, and the Task is approved (spec signed-builds), for a refusal, no answer and a file that isn't valid YAML.
// Scenario: Unreadable, and nobody approved the Task (spec signed-builds): the same output, with the warning, and no failure.
// No answer in time is the connection that is dropped: the client's own minute isn't waited for here.
func TestTheCatalogueCannotBeRead(t *testing.T) {
	for name, file := range map[string]string{"refused": refused, "dropped": dropped, "a link": link, "invalid": "kind: [Location", "not a map": "- a\n- b\n"} {
		for _, work := range []string{"build", "task", "implement"} {
			got, printed, code := newCatalogs(t, map[string]string{"loom-e2e": file}).decide(t, work, "loom-e2e")
			warning := "::warning::Tasks in tunnel49/loom-e2e need a signed approval: its catalog-info.yaml on main couldn't be read: "
			if got != "needed=true\n" || code != 0 || !strings.HasPrefix(printed, warning) || strings.Count(printed, "\n") != 1 || len(printed) == len(warning)+1 {
				t.Errorf("%s, %s: %q, exit code %d, %q", name, work, got, code, printed)
			}
		}
	}
	if _, printed, _ := newCatalogs(t, map[string]string{"loom-e2e": refused}).decide(t, "build", "loom-e2e"); !strings.Contains(printed, "rate limit exceeded") {
		t.Errorf("the warning doesn't say what went wrong: %q", printed)
	}
}

// Scenario: A Step that needs no signature (spec signed-builds), now without reading a catalogue. trial, which a push starts
// without an issue, is one too.
// Scenario: A Step that is added later (spec signed-builds).
func TestTheStepsThatNeedNoSignature(t *testing.T) {
	free := []string{"propose", "record", "discuss", "split", "trial"}
	files, err := filepath.Glob(loom + "/config/sandbox/*.yaml")
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	steps := []string{"review-two"}
	for _, f := range files {
		steps = append(steps, strings.TrimSuffix(filepath.Base(f), ".yaml"))
	}
	for _, step := range free {
		if !slices.Contains(steps, step) {
			t.Errorf("loom has no step %s", step)
		}
		c := newCatalogs(t, nil)
		if got, printed, _ := c.decide(t, step, "dialekt"); got != "needed=false\n" || printed != "" || *c.requests != 0 {
			t.Errorf("%s: %q, %q, %d requests", step, got, printed, *c.requests)
		}
	}
	for _, step := range steps {
		if !slices.Contains(free, step) {
			if got, _, _ := newCatalogs(t, nil).decide(t, step, "dialekt"); got != "needed=true\n" {
				t.Errorf("%s: %q, want a signature", step, got)
			}
		}
	}
}

// Where the output can't be written, the job stops.
func TestTheOutputCannotBeWritten(t *testing.T) {
	var out bytes.Buffer
	if code := signedbuilds.Main(func(string) string { return "" }, &out); code != 1 || !strings.Contains(out.String(), "::error::") {
		t.Errorf("exit code %d, %s", code, out.String())
	}
}

// Scenario: The list goes (spec signed-builds): nothing in loom lists the repositories in its place.
func TestNoListIsLeft(t *testing.T) {
	if _, err := os.Stat(loom + "/config/unsigned-repositories.yaml"); !os.IsNotExist(err) {
		t.Errorf("the list is still there: %v", err)
	}
}
