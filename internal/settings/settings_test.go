// Package settings_test checks where the workflows get the values that belong to one organization: from
// the branch environment, through .github/actions/settings.
package settings_test

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

type step struct {
	Name string
	If   string
	Uses string
	Run  string
	With map[string]string
}

type workflow struct {
	Jobs map[string]struct{ Steps []step }
}

// read gives the text of a file under .github and its content.
func read(t *testing.T, name string, into any) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", ".github", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal(data, into); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return string(data)
}

// find gives the index of the first step for which is holds, -1 when there is none.
func find(steps []step, is func(step) bool) int {
	for i, s := range steps {
		if is(s) {
			return i
		}
	}
	return -1
}

func settings(s step) bool {
	return strings.HasSuffix(strings.TrimSuffix(s.Uses, "@main"), "/.github/actions/settings")
}

func using(action string) func(step) bool {
	return func(s step) bool { return strings.HasPrefix(s.Uses, action+"@") }
}

// theAction is the action behind the scenarios below: it checks out the branch, and hands its settings on.
func theAction(t *testing.T) (inputs map[string]struct{ Default string }, checkout, handOn step) {
	t.Helper()
	var action struct {
		Inputs map[string]struct{ Default string }
		Runs   struct{ Steps []step }
	}
	read(t, "actions/settings/action.yaml", &action)
	steps := action.Runs.Steps
	if len(steps) != 2 {
		t.Fatalf("%d steps, want the checkout and the one that hands the settings on", len(steps))
	}
	return action.Inputs, steps[0], steps[1]
}

func TestTheActionReadsTheBranch(t *testing.T) {
	inputs, checkout, _ := theAction(t)
	if ref := checkout.With["ref"]; !using("actions/checkout")(checkout) || ref != "refs/heads/environment" {
		t.Errorf("the first step uses %s with ref %q, want a checkout of refs/heads/environment", checkout.Uses, ref)
	}
	// The repository is named, since the action also runs in repositories without such a branch.
	if repo := checkout.With["repository"]; repo != "tunnel49/${{ inputs.from }}" || inputs["from"].Default != "loom" {
		t.Errorf("the branch is read from the repository %q, by default %q, want loom's", repo, inputs["from"].Default)
	}
	if checkout.With["path"] != "environment" || inputs["names"].Default != "" {
		t.Errorf("the branch goes to %q, and the names are %q by default", checkout.With["path"], inputs["names"].Default)
	}
}

// Not a scenario: weave#120 moves settings and changes no Behaviour. A job gets the settings that it names, or all of them.
func TestTheActionHandsOnTheSettings(t *testing.T) {
	const file = "A=1\nLD_PRELOAD=x\nAB=2\nEMPTY=\n"
	for _, c := range []struct{ names, env, missing string }{
		{"", file, ""},
		{"AB", "AB=2\n", ""},
		{"AB A", "AB=2\nA=1\n", ""},
		{"B", "", "B is missing: it belongs in settings.env on the branch environment of tunnel49/weave"},
		{"EMPTY", "", "EMPTY is missing"},
	} {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "environment"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "environment", "settings.env"), []byte(file), 0o644); err != nil {
			t.Fatal(err)
		}
		_, _, handOn := theAction(t)
		cmd := exec.Command("bash", "-eo", "pipefail", "-c", handOn.Run) // as GitHub runs a step with `shell: bash`
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "FROM=weave", "NAMES="+c.names, "GITHUB_ENV="+filepath.Join(dir, "env"))
		out, err := cmd.CombinedOutput()
		if (err != nil) != (c.missing != "") || !strings.Contains(string(out), c.missing) {
			t.Errorf("names %q: %v, and the log says %q", c.names, err, out)
		}
		if env, _ := os.ReadFile(filepath.Join(dir, "env")); string(env) != c.env {
			t.Errorf("names %q hand on %q, want %q", c.names, env, c.env)
		}
	}
}

// Scenario: The sandbox's jobs read the branch before they sign in (spec organization-settings).
func TestTheSandboxsJobsReadTheBranchBeforeTheySignIn(t *testing.T) {
	signIns := 0
	for _, name := range []string{"sandbox.yaml", "finalize.yaml"} {
		var w workflow
		read(t, "workflows/"+name, &w)
		for id, job := range w.Jobs {
			signIn := find(job.Steps, using("google-github-actions/auth"))
			if signIn < 0 {
				continue
			}
			signIns++
			if at := find(job.Steps, settings); at < 0 || at > signIn {
				t.Errorf("%s, job %s: the settings are step %d and the sign-in step %d", name, id, at, signIn)
			}
			with := job.Steps[signIn].With
			if got := with["workload_identity_provider"]; got != "${{ env.WIF_PROVIDER }}" {
				t.Errorf("%s, job %s signs in with the provider %q", name, id, got)
			}
			if got := with["project_id"]; got != "${{ env.GOOGLE_PROJECT }}" {
				t.Errorf("%s, job %s signs in to the project %q", name, id, got)
			}
		}
	}
	if signIns != 3 {
		t.Errorf("%d jobs sign in to Google Cloud, want prepare, act and finalize", signIns)
	}
}

// Scenario: The App that opens pull requests (spec organization-settings).
func TestTheAppThatOpensPullRequests(t *testing.T) {
	var w workflow
	read(t, "workflows/finalize.yaml", &w)
	steps := w.Jobs["finalize"].Steps
	token := find(steps, func(s step) bool {
		return using("actions/create-github-app-token")(s) && s.With["permission-contents"] == "write"
	})
	if token < 0 || steps[token].With["client-id"] != "${{ env.FINALIZE_CLIENT_ID }}" {
		t.Errorf("finalize doesn't sign in with the settings' FINALIZE_CLIENT_ID (step %d)", token)
	}
}

// Not a scenario: loom#936 and loom#937 change no behaviour. The Apps of intake, audit-dispatch and audit have no private key: each
// workflow signs in with its own identity and the client ID from the settings, which it reads first.
func TestTheAppsThatTrustAWorkflow(t *testing.T) {
	for name, id := range map[string]string{"intake": "INTAKE_CLIENT_ID", "audit-dispatch": "AUDIT_DISPATCH_CLIENT_ID", "audit": "AUDIT_CLIENT_ID"} {
		var w struct {
			Jobs map[string]struct {
				Permissions map[string]string
				Environment any
				Steps       []step
			}
		}
		text := read(t, "workflows/"+name+".yaml", &w)
		job := w.Jobs[name]
		token := find(job.Steps, using("actions/create-github-app-token"))
		if token < 0 || job.Steps[token].With["client-id"] != "${{ env."+id+" }}" {
			t.Errorf("%s doesn't sign in with the settings' %s (step %d)", name, id, token)
			continue
		}
		if at := find(job.Steps, settings); at < 0 || at > token {
			t.Errorf("%s: the settings are step %d and the sign-in step %d", name, at, token)
		}
		if with := job.Steps[max(find(job.Steps, settings), 0)].With; name == "audit" && (with["from"] != "weave" || with["names"] != id) {
			t.Errorf("audit, which runs in temple, takes its settings with %v, want %s from weave", with, id)
		}
		if job.Permissions["id-token"] != "write" {
			t.Errorf("%s can't ask for its identity token: %v", name, job.Permissions)
		}
		if job.Environment != nil || strings.Contains(text, "secrets.") {
			t.Errorf("%s still uses an environment or a secret", name)
		}
	}
}

// Not a scenario: weave#120 moves settings and changes no Behaviour. A build goes on without Grafana, so weave's settings
// can't stop it.
func TestWhoSendsToGrafanaTakesItsAddressFromWeave(t *testing.T) {
	for _, name := range []string{"build", "score-pillars"} {
		var w struct {
			Jobs map[string]struct {
				Steps []struct {
					step            `yaml:",inline"`
					ContinueOnError any `yaml:"continue-on-error"`
				}
			}
		}
		read(t, "workflows/"+name+".yaml", &w)
		found := 0
		for _, job := range w.Jobs {
			for _, s := range job.Steps {
				if !settings(s.step) || s.With["from"] != "weave" {
					continue
				}
				found++
				if s.With["names"] != "GRAFANA_OTLP_URL GRAFANA_OTLP_USER" || (s.ContinueOnError == true) != (name == "build") {
					t.Errorf("%s takes %v from weave, and goes on without them: %v", name, s.With, s.ContinueOnError)
				}
			}
		}
		if found != 1 {
			t.Errorf("%s reads weave's settings %d times, want once", name, found)
		}
	}
}

// Scenario: The token for the comment (spec step-result).
func TestTheTokenForTheComment(t *testing.T) {
	var w workflow
	read(t, "workflows/finalize.yaml", &w)
	tokens := 0
	for _, s := range w.Jobs["finalize"].Steps {
		if !using("actions/create-github-app-token")(s) || s.If != "steps.check.outputs.result == 'findings'" {
			continue
		}
		tokens++
		want := map[string]string{"client-id": "${{ env.FINALIZE_CLIENT_ID }}", "owner": "tunnel49",
			"repositories": "${{ inputs.repository }}", "permission-pull-requests": "write"}
		if !maps.Equal(s.With, want) {
			t.Errorf("after a review the App signs in with %v, want %v", s.With, want)
		}
	}
	if tokens != 1 {
		t.Errorf("%d tokens for a review's comment, want 1", tokens)
	}
}

// Scenario: app-setup's workflow (spec organization-settings).
func TestAppSetupsWorkflow(t *testing.T) {
	var w workflow
	text := read(t, "workflows/app-setup.yaml", &w)
	steps := w.Jobs["app-setup"].Steps
	at := find(steps, settings)
	convert := find(steps, func(s step) bool { return strings.Contains(s.Run, "app-setup.sh convert") })
	if at < 0 || at > convert {
		t.Errorf("the settings are step %d and the one-time code's use step %d", at, convert)
	}
	if strings.Contains(text, "vars.") {
		t.Error("the workflow reads a repository variable")
	}
}

// Scenarios: No right to write, Tasks and a question (spec step-result), as far as finalize.yaml goes: every sign-in as the App asks for a patch or
// findings, so that with an answer the job gets no token that can write.
func TestNoTokenThatCanWriteForAnAnswer(t *testing.T) {
	var w workflow
	read(t, "workflows/finalize.yaml", &w)
	tokens := 0
	for _, s := range w.Jobs["finalize"].Steps {
		if !using("actions/create-github-app-token")(s) {
			continue
		}
		tokens++
		patch, findings := strings.Contains(s.If, "steps.check.outputs.result == 'patch'"), strings.Contains(s.If, "steps.check.outputs.result == 'findings'")
		if patch == findings || strings.Contains(s.If, "||") || strings.Contains(s.If, "!=") || strings.Contains(s.If, "answer") || strings.Contains(s.If, "tasks") {
			t.Errorf("the sign-in as the App %q runs under %q, which isn't for a patch or findings alone", s.Name, s.If)
		}
	}
	if tokens == 0 {
		t.Error("finalize doesn't sign in as the App")
	}
}
