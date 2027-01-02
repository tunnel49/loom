package prepare_test

import (
	"archive/tar"
	"bytes"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

const askingForTheFix = "instructions: Review it.\nresult: findings\nlast-fix: true\npermissions:\n  readable: [\"/\"]\n"

// reviewing runs the prepare job for a reviewer with definition, for the second commit of a checkout whose first
// commit changed internal/greet/greet.go and whose second, the fix, docs/notes.md. change makes the pull request that has
// that commit from its newest, as in fixing. It gives the job, a way to read what it handed on, and the commit's ID.
func reviewing(t *testing.T, definition, issue string, change func(p *githubtest.Pull)) (job, func(string) string, string) {
	t.Helper()
	origin := t.TempDir()
	commit := filepath.Join(t.TempDir(), "checkout")
	git(t, origin, "init", "--quiet", "-b", "main")
	commitFile(t, origin, "base.txt", "base\n")
	base := git(t, origin, "rev-parse", "HEAD")
	commitOn := commit
	commit = origin
	if err := os.MkdirAll(filepath.Join(commit, "internal", "greet"), 0o755); err != nil {
		t.Fatal(err)
	}
	commitFile(t, commit, "internal/greet/greet.go", "package greet\n")
	if err := os.MkdirAll(filepath.Join(commit, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	commitFile(t, commit, "docs/notes.md", "Notes.\n")
	sha := git(t, commit, "rev-parse", "HEAD")
	git(t, origin, "clone", "--quiet", "--depth=2", "file://"+origin, commitOn)
	commit = commitOn
	p := &githubtest.Pull{State: "open", Author: "tunnel49-loom-finalize[bot]", Branch: "implement/7-count-words", Base: "main",
		Head: sha, CommittedAt: made}
	change(p)
	tell := someone()
	tell.Compare = &githubtest.Compare{MergeBase: func(string) string { return base }}
	kms := envelopetest.CloudKMS(t, "", 0)
	env := map[string]string{
		"STEP": "r", "COMMIT_DIR": commit, "REPOSITORY": "tunnel49/loom-e2e", "ISSUE": issue, "GITHUB_REPOSITORY": "tunnel49/loom",
		"GH_TOKEN": githubtest.Token, "GITHUB_API_URL": githubtest.GitHubWith(t, tell, fixRoles, p),
	}
	loom := tree(t, map[string]string{"config/sandbox/r.yaml": definition})
	j := runWith(t, kms, loom, env)
	return j, func(name string) string { return string(open(t, kms, j, name)) }, sha
}

// runWith runs the prepare job on a loom checkout.
func runWith(t *testing.T, kms envelope.CloudKMS, loom string, more map[string]string) job {
	t.Helper()
	upload, temp := t.TempDir(), t.TempDir()
	outputs := filepath.Join(t.TempDir(), "outputs")
	t.Setenv("TMPDIR", temp)
	env := map[string]string{"UPLOAD_DIR": upload, "GOOGLE_TOKEN": kms.Token, "ARTIFACT_KEY": kms.Key, "CLOUDKMS_API_URL": kms.URL,
		"GITHUB_OUTPUT": outputs, "SIGNATURE_NEEDED": "false"}
	maps.Copy(env, more)
	var log bytes.Buffer
	j := job{upload: map[string][]byte{}}
	j.code = prepare.Main(loom, func(name string) string { return env[name] }, &log)
	j.log = log.String()
	if set, err := os.ReadFile(outputs); err == nil {
		j.outputs = string(set)
	}
	files, err := os.ReadDir(upload)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if j.upload[f.Name()], err = os.ReadFile(filepath.Join(upload, f.Name())); err != nil {
			t.Fatal(err)
		}
	}
	return j
}

// packedFiles gives the files of the workspace that the job handed on, by path.
func packedFiles(t *testing.T, workspace string) map[string]string {
	t.Helper()
	files := map[string]string{}
	r := tar.NewReader(strings.NewReader(workspace))
	for {
		h, err := r.Next()
		if errors.Is(err, io.EOF) {
			return files
		}
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		files[h.Name] = string(b)
	}
}

// answerTo is the answer that finalize writes in a thread for the fix at commit.
func answerTo(commit, state, words string) string {
	return "The agent says that this is **" + state + "**, in [" + commit[:7] + "](https://github.com/tunnel49/loom-e2e/commit/" + commit +
		") of [this run](https://github.com/tunnel49/loom/actions/runs/1). Its words:\n\n```\n" + words + "\n```"
}

// Scenario: The fix beside the whole change (spec agent-sandbox).
func TestLastFixBesideTheWholeChange(t *testing.T) {
	j, opened, _ := reviewing(t, askingForTheFix, "7", func(p *githubtest.Pull) {})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	files := packedFiles(t, opened("workspace.tar.sealed"))
	fix, change := files["fix.diff"], files["change.diff"]
	if !strings.Contains(fix, "+++ b/docs/notes.md") || strings.Contains(fix, "greet.go") || strings.Count(fix, "diff --git") != 1 {
		t.Errorf("fix.diff is not the change to docs/notes.md alone:\n%s", fix)
	}
	if !strings.Contains(change, "+++ b/docs/notes.md") || !strings.Contains(change, "+++ b/internal/greet/greet.go") {
		t.Errorf("change.diff lacks a change to one of the two files:\n%s", change)
	}
}

// Scenario: A reviewer that doesn't ask for the last fix (spec agent-sandbox), for the three reviewers of config/sandbox.
func TestReviewersThatDontAskForTheLastFix(t *testing.T) {
	finding := githubtest.Thread{Comments: []githubtest.Text{{ID: 901, Body: "Unchecked error.", Author: "tunnel49-loom-finalize[bot]", At: before, Path: "internal/greet/greet.go", Line: 1}}}
	for _, name := range []string{"review", "review-general", "review-with-history"} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", name+".yaml"))
			if err != nil {
				t.Fatal(err)
			}
			j, opened, _ := reviewing(t, string(data), "7", func(p *githubtest.Pull) { p.Threads = []githubtest.Thread{finding} })
			if j.code != 0 {
				t.Fatalf("exit code %d:\n%s", j.code, j.log)
			}
			if _, ok := packedFiles(t, opened("workspace.tar.sealed"))["fix.diff"]; ok {
				t.Error("the agent finds a fix.diff")
			}
			if told := opened("issue.md.sealed"); strings.Contains(told, "Unchecked error.") || strings.Contains(told, "901") {
				t.Errorf("the agent is told the finding:\n%s", told)
			}
		})
	}
}

// Scenario: No pull request of the factory's ends in the commit (spec agent-sandbox), each of its cases.
func TestLastFixOnACommitOfNoPullRequest(t *testing.T) {
	for name, c := range map[string]func(p *githubtest.Pull){
		"not the newest":  func(p *githubtest.Pull) { p.Older, p.Head = []string{p.Head}, strings.Repeat("a", 40) },
		"closed":          func(p *githubtest.Pull) { p.State = "closed" },
		"a person's":      func(p *githubtest.Pull) { p.Author = "ada" },
		"another issue's": func(p *githubtest.Pull) { p.Branch = "implement/8-count-words" },
	} {
		t.Run(name, func(t *testing.T) {
			j, _, sha := reviewing(t, askingForTheFix, "7", c)
			wantRefused(t, j, "commit "+sha+": no open pull request of the factory's for tunnel49/loom-e2e#7 ends in it")
		})
	}
	t.Run("no issue", func(t *testing.T) {
		j, _, _ := reviewing(t, askingForTheFix, "", func(p *githubtest.Pull) {})
		wantRefused(t, j, "there is no issue")
	})
}

const bot = "tunnel49-loom-finalize[bot]"

func finding(id int64, body, at string, path string, line int, more ...githubtest.Text) githubtest.Thread {
	return githubtest.Thread{Comments: append([]githubtest.Text{{ID: id, Body: body, Author: bot, At: at, Path: path, Line: line}}, more...)}
}

// Scenario: Findings from before and after the fix (spec agent-sandbox).
func TestLastFixTellsTheOpenFindings(t *testing.T) {
	var sha string
	closed := func(th githubtest.Thread) githubtest.Thread { th.Resolved = true; return th }
	j, opened, sha := reviewing(t, askingForTheFix, "7", func(p *githubtest.Pull) {
		sha = p.Head
		other := strings.Repeat("b", 40)
		p.Threads = []githubtest.Thread{
			closed(finding(901, "Closed by this fix.", before, "internal/greet/greet.go", 3,
				githubtest.Text{ID: 911, Body: answerTo(sha, "fixed", "Done."), Author: bot, At: after1})),
			finding(902, "Left open by this fix.", before, "internal/greet/greet.go", 5,
				githubtest.Text{ID: 912, Body: answerTo(sha, "for a person", "Not sure."), Author: bot, At: after1}),
			closed(finding(903, "Closed by an earlier fix.", before, "docs/old.md", 2,
				githubtest.Text{ID: 913, Body: answerTo(other, "fixed", "Done before."), Author: bot, At: before})),
			finding(904, "Made on the new commit.", after2, "docs/notes.md", 1),
			closed(finding(905, "Closed by a person.", before, "docs/notes.md", 1)),
		}
	})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	told := opened("issue.md.sealed")
	for _, want := range []string{"thread 901, on internal/greet/greet.go, line 3:\n\nClosed by this fix.", "thread 902, on internal/greet/greet.go, line 5:\n\nLeft open by this fix."} {
		if !strings.Contains(told, want) {
			t.Errorf("the agent isn't told %q:\n%s", want, told)
		}
	}
	for _, not := range []string{"903", "earlier fix", "904", "new commit", "905", "Closed by a person", "Done.", "Not sure.", "closed", "resolved"} {
		if strings.Contains(strings.Replace(told, "Closed by this fix.", "", 1), not) {
			t.Errorf("the agent is told %q:\n%s", not, told)
		}
	}
}

// Scenario: What the fixes' agents answered (spec agent-sandbox).
func TestLastFixTellsEarlierAnswersOnly(t *testing.T) {
	j, opened, _ := reviewing(t, askingForTheFix, "7", func(p *githubtest.Pull) {
		other := strings.Repeat("b", 40)
		p.Threads = []githubtest.Thread{
			{Resolved: true, Comments: []githubtest.Text{
				{ID: 901, Body: "First.", Author: bot, At: before, Path: "docs/notes.md", Line: 1},
				{ID: 911, Body: answerTo(other, "for a person", "Earlier words."), Author: bot, At: before},
				{ID: 912, Body: answerTo(p.Head, "fixed", "Last words."), Author: bot, At: after1},
			}},
			{Resolved: true, Comments: []githubtest.Text{
				{ID: 902, Body: "Second.", Author: bot, At: before, Path: "docs/notes.md", Line: 2},
				{ID: 913, Body: answerTo(p.Head, "fixed", "Other last words."), Author: bot, At: after1},
			}},
		}
	})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	told := opened("issue.md.sealed")
	for _, want := range []string{"thread 901, on docs/notes.md, line 1:\n\nFirst.", "thread 902, on docs/notes.md, line 2:\n\nSecond.", "Earlier words."} {
		if !strings.Contains(told, want) {
			t.Errorf("the agent isn't told %q:\n%s", want, told)
		}
	}
	for _, not := range []string{"Last words", "Other last words", "**fixed**"} {
		if strings.Contains(told, not) {
			t.Errorf("the agent is told %q:\n%s", not, told)
		}
	}
}

// Scenario: A finding whose line the fix changed (spec agent-sandbox).
func TestLastFixTellsAnOutdatedLine(t *testing.T) {
	j, opened, _ := reviewing(t, askingForTheFix, "7", func(p *githubtest.Pull) {
		th := finding(901, "Under the fix.", before, "internal/greet/greet.go", 4)
		th.Comments[0].Outdated = true
		p.Threads = []githubtest.Thread{th}
	})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if told, want := opened("issue.md.sealed"), "thread 901, on internal/greet/greet.go, line 4 of an older commit:\n\nUnder the fix."; !strings.Contains(told, want) {
		t.Errorf("the agent isn't told %q:\n%s", want, told)
	}
}

// Scenario: No finding was open (spec agent-sandbox).
func TestLastFixWithNoFindingOpen(t *testing.T) {
	j, opened, _ := reviewing(t, askingForTheFix, "7", func(p *githubtest.Pull) {})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if told := opened("issue.md.sealed"); !strings.Contains(told, "No finding of the reviewers on the pull request "+prURL+" was open when its newest commit, the last fix, began.") {
		t.Errorf("the agent isn't told that none was open:\n%s", told)
	}
}

// Scenario: GitHub refuses the findings (spec agent-sandbox), each of its cases.
func TestLastFixGitHubRefuses(t *testing.T) {
	t.Run("the pull request", func(t *testing.T) {
		j, _, _ := reviewing(t, askingForTheFix, "7", func(p *githubtest.Pull) { p.Refusal = "Resource not accessible by integration" })
		wantRefused(t, j, "Resource not accessible by integration")
	})
	t.Run("a role", func(t *testing.T) {
		j, _, _ := reviewing(t, askingForTheFix, "7", func(p *githubtest.Pull) {
			p.Threads = []githubtest.Thread{finding(901, "F.", before, "docs/notes.md", 1, githubtest.Text{ID: 911, Body: "Hm.", Author: "nobody-known", At: after1})}
		})
		wantRefused(t, j, "nobody-known is not a user")
	})
}

// Scenario: Others wrote in a finding's thread (spec agent-sandbox).
func TestLastFixTellsOnlyWhatWritersWrote(t *testing.T) {
	j, opened, _ := reviewing(t, askingForTheFix, "7", func(p *githubtest.Pull) {
		p.Threads = []githubtest.Thread{finding(901, "The finding.", before, "docs/notes.md", 1,
			githubtest.Text{ID: 911, Body: "From wren.", Author: "wren", At: after1},
			githubtest.Text{ID: 912, Body: "From eve.", Author: "eve", At: after1},
			githubtest.Text{ID: 913, Body: "From a bot.", Author: "dependabot[bot]", At: after1},
			githubtest.Text{ID: 914, Body: "From wren, changed by eve.", Author: "wren", At: after1, Editor: "eve", EditedAt: after2})}
	})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	told := opened("issue.md.sealed")
	for _, want := range []string{"The finding.", "wren wrote this in thread 901:\n\nFrom wren."} {
		if !strings.Contains(told, want) {
			t.Errorf("the agent isn't told %q:\n%s", want, told)
		}
	}
	for _, not := range []string{"From eve", "From a bot", "changed by eve"} {
		if strings.Contains(told, not) || strings.Contains(j.log, not) {
			t.Errorf("%q is told or logged", not)
		}
	}
	for _, who := range []string{"eve", "dependabot[bot]"} {
		if !strings.Contains(j.log, who) {
			t.Errorf("the log doesn't name %s:\n%s", who, j.log)
		}
	}
}

// Scenario: No pull request of the factory's ends in the commit (spec agent-sandbox), a commit with no parent: there is no fix.
func TestLastFixOfACommitWithNoParent(t *testing.T) {
	commit := t.TempDir()
	git(t, commit, "init", "--quiet", "-b", "main")
	commitFile(t, commit, "a.txt", "a\n")
	loom := tree(t, map[string]string{"config/sandbox/r.yaml": askingForTheFix})
	_, err := prepare.Run(loom, "r", commit, t.TempDir(), "", func(string) string { return "" })
	if err == nil || !strings.Contains(err.Error(), "reading what the commit changed from its parent") {
		t.Errorf("Run = %v, want a refusal to read what the commit changed from its parent", err)
	}
}

// Scenario: GitHub refuses the findings (spec agent-sandbox), the cases that the pull request's lists show.
func TestLastFixGitHubRefusesThreads(t *testing.T) {
	for name, c := range map[string]struct {
		change func(p *githubtest.Pull)
		want   string
	}{
		"no newest commit": {func(p *githubtest.Pull) { p.NoCommits = true }, "GitHub has no commit of it"},
		"the threads":      {func(p *githubtest.Pull) { p.ThreadsRefusal = "Threads are refused" }, "Threads are refused"},
		"a long thread": {func(p *githubtest.Pull) {
			th := finding(901, "F.", before, "docs/notes.md", 1)
			th.More = true
			p.Threads = []githubtest.Thread{th}
		}, "a thread has more than 100 comments"},
	} {
		t.Run(name, func(t *testing.T) {
			j, _, _ := reviewing(t, askingForTheFix, "7", c.change)
			wantRefused(t, j, c.want)
		})
	}
}

// Scenario: Others wrote in a finding's thread (spec agent-sandbox), the cases of a thread of a person's, a finding that
// a stranger changed, and a writer GitHub no longer knows.
func TestLastFixLeavesOutWhatIsNotTold(t *testing.T) {
	changed := finding(902, "Changed by eve.", before, "docs/notes.md", 2)
	changed.Comments[0].Editor, changed.Comments[0].EditedAt = "eve", after1
	j, opened, _ := reviewing(t, askingForTheFix, "7", func(p *githubtest.Pull) {
		p.Threads = []githubtest.Thread{
			{Comments: []githubtest.Text{{ID: 901, Body: "A person's.", Author: "wren", At: before, Path: "docs/notes.md", Line: 1}}},
			changed,
			finding(903, "Kept.", before, "docs/notes.md", 3, githubtest.Text{ID: 913, Body: "Gone.", Author: "", At: after1}),
		}
	})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	told := opened("issue.md.sealed")
	if !strings.Contains(told, "Kept.") {
		t.Errorf("the agent isn't told the finding that stayed:\n%s", told)
	}
	for _, not := range []string{"A person's.", "Changed by eve.", "Gone."} {
		if strings.Contains(told, not) || strings.Contains(j.log, not) {
			t.Errorf("%q is told or logged", not)
		}
	}
	for _, want := range []string{"eve, who lacks Write", "a user GitHub no longer knows"} {
		if !strings.Contains(j.log, want) {
			t.Errorf("the log lacks %q:\n%s", want, j.log)
		}
	}
}

// Scenario: Others wrote in a finding's thread (spec agent-sandbox), the fix's answer edited by someone with Write.
func TestLastFixKnowsItsAnswerWhoeverEdited(t *testing.T) {
	j, opened, _ := reviewing(t, askingForTheFix, "7", func(p *githubtest.Pull) {
		sha := p.Head
		edited := func(id int64, state string) githubtest.Text {
			return githubtest.Text{ID: id, Body: answerTo(sha, state, "Words."), Author: bot, At: after1, Editor: "wren", EditedAt: after2}
		}
		closed := finding(901, "Closed by this fix.", before, "docs/notes.md", 1, edited(911, "fixed"))
		closed.Resolved = true
		p.Threads = []githubtest.Thread{closed,
			finding(902, "Left open.", before, "docs/notes.md", 1, edited(912, "for a person"))}
	})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	told := opened("issue.md.sealed")
	for _, want := range []string{"Closed by this fix.", "Left open."} {
		if !strings.Contains(told, want) {
			t.Errorf("the agent isn't told %q:\n%s", want, told)
		}
	}
	for _, not := range []string{"wren wrote", "fixed", "for a person", "Words."} {
		if strings.Contains(told, not) {
			t.Errorf("the agent is told %q:\n%s", not, told)
		}
	}
}
