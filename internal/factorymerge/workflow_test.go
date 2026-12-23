package factorymerge_test

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// Scenario: A refused merge (spec factory-merge): in the workflow, the App's sign-in comes after the check
// and takes the repository from it, so a check that failed, or found nothing to merge, leaves none.
func TestTheAppSignsInAfterTheCheck(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/factory-merge.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var w struct {
		On   map[string]any
		Jobs map[string]struct {
			If          string
			Permissions map[string]string
			Steps       []struct {
				ID, If, Uses, Run string
				With, Env         map[string]string
			}
		}
	}
	if err := yaml.Unmarshal(data, &w); err != nil {
		t.Fatal(err)
	}
	job := w.Jobs["merge"]
	if len(w.Jobs) != 1 || len(w.On) != 1 || w.On["workflow_dispatch"] == nil || job.If != "github.ref == 'refs/heads/main'" {
		t.Errorf("jobs %v, events %v, if %q; want the job merge alone, started on request and on main",
			slices.Collect(maps.Keys(w.Jobs)), w.On, job.If)
	}
	for scope, access := range job.Permissions {
		if access != "read" && scope != "id-token" {
			t.Errorf("the job's own token has %s: %s", scope, access)
		}
	}
	const repository = "steps.check.outputs.repository"
	n := len(job.Steps)
	if n < 3 {
		t.Fatalf("%d steps", n)
	}
	check, signIn, merge := job.Steps[n-3], job.Steps[n-2], job.Steps[n-1]
	if check.ID != "check" || check.Run != "go run ./cmd/factory-merge" || check.If != "" || check.Env["GH_TOKEN"] != "${{ github.token }}" {
		t.Errorf("the check is %+v", check)
	}
	if !strings.HasPrefix(signIn.Uses, "actions/create-github-app-token@") || signIn.If != repository ||
		signIn.With["repositories"] != "${{ "+repository+" }}" {
		t.Errorf("after the check comes %+v, want the sign-in to the repository it names", signIn)
	}
	for name, value := range signIn.With {
		if strings.HasPrefix(name, "permission-") && name+": "+value != "permission-contents: write" {
			t.Errorf("the App's token has %s: %s", name, value)
		}
	}
	if signIn.With["permission-contents"] != "write" {
		t.Error("the App's token isn't limited to contents")
	}
	if merge.Run != "go run ./cmd/factory-merge merge" || merge.If != repository || merge.Env["GH_TOKEN"] != "${{ steps.token.outputs.token }}" {
		t.Errorf("after the sign-in comes %+v, want the merge", merge)
	}
}

// Scenario: A repository that isn't on the list (spec factory-merge): loom's own list starts empty.
func TestTheListStartsEmpty(t *testing.T) {
	data, err := os.ReadFile("../../config/factory-repositories.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var list map[string][]string
	if err := yaml.Unmarshal(data, &list); err != nil || len(list) != 1 || len(list["repositories"]) > 0 {
		t.Errorf("the list is %v (%v)", list, err)
	}
}
