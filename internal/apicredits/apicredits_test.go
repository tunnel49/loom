package apicredits //nolint:testpackage // it tests what the package keeps to itself

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// answer is what a service answers: a status, 200 when 0, and a body.
type answer struct {
	status int
	body   string
}

// run runs Main against a fake GitHub and a fake Claude API, and gives what it printed, the output it wrote and the requests.
func run(t *testing.T, github, exchange, message answer, change map[string]string) (printed, output string, code int, asked map[string]string) {
	t.Helper()
	asked = map[string]string{}
	answers := map[string]answer{"/github": github, "/v1/oauth/token": exchange, "/v1/messages": message}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		asked[r.URL.Path] = r.Method + " " + r.URL.Query().Get("audience") + " " + r.Header.Get("Authorization") + " " + string(body)
		a := answers[r.URL.Path]
		if a.status == 0 {
			a.status = 200
		}
		if a.status == 1 { // the connection breaks in the middle of the answer
			w.Header().Set("Content-Length", "100")
			return
		}
		w.WriteHeader(a.status)
		io.WriteString(w, a.body)
	}))
	defer s.Close()
	file := filepath.Join(t.TempDir(), "output")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{
		"ACTIONS_ID_TOKEN_REQUEST_URL": s.URL + "/github?v=1", "ACTIONS_ID_TOKEN_REQUEST_TOKEN": "job",
		"CLAUDE_FEDERATION_RULE": "fdrl_1", "CLAUDE_ORGANIZATION": "org", "CLAUDE_WORKSPACE": "wrkspc_1", "GITHUB_OUTPUT": file,
	}
	for k, v := range change {
		env[k] = v
	}
	var out strings.Builder
	code = Main(s.URL, func(k string) string { return env[k] }, &out)
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return out.String(), string(data), code, asked
}

var (
	jwt   = answer{body: `{"value":"jwt"}`}
	token = answer{body: `{"access_token":"sk-ant-oat01-x"}`}
	fine  = answer{body: `{}`}
)

func TestTheCreditsPay(t *testing.T) {
	printed, output, code, asked := run(t, jwt, token, fine, nil)
	if code != 0 || output != "token=sk-ant-oat01-x\n" {
		t.Fatalf("exit %d, output %q", code, output)
	}
	if !strings.HasPrefix(printed, "::add-mask::sk-ant-oat01-x\n") || !strings.Contains(printed, "::notice title=Paid by the API credits::") {
		t.Errorf("printed %q", printed)
	}
	if asked["/github"] != "GET https://api.anthropic.com Bearer job " {
		t.Errorf("GitHub got %q", asked["/github"])
	}
	exchange, _ := strings.CutPrefix(asked["/v1/oauth/token"], "POST   ")
	var sent map[string]string
	if err := json.Unmarshal([]byte(exchange), &sent); err != nil {
		t.Fatalf("%q: %v", exchange, err)
	}
	if sent["assertion"] != "jwt" || sent["federation_rule_id"] != "fdrl_1" || sent["organization_id"] != "org" || sent["workspace_id"] != "wrkspc_1" ||
		sent["grant_type"] != "urn:ietf:params:oauth:grant-type:jwt-bearer" {
		t.Errorf("the exchange got %v", sent)
	}
	if !strings.HasPrefix(asked["/v1/messages"], "POST  Bearer sk-ant-oat01-x {") {
		t.Errorf("the question was %q", asked["/v1/messages"])
	}
}

func TestTheSubscriptionPays(t *testing.T) {
	for name, c := range map[string]struct {
		github, exchange, message answer
		change                    map[string]string
		says                      []string
	}{
		"the credits are used up": {jwt, token, answer{400, `{"error":{"message":"Your credit balance is too low"}}`}, nil,
			[]string{"::notice title=Paid by the subscription::", "credit balance is too low"}},
		"Anthropic doesn't trust the job": {jwt, answer{401, `{"error":{"message":"Authentication failed"}}`}, fine, nil,
			[]string{"::warning title=Paid by the subscription::", "Claude's token: 401", "Authentication failed"}},
		"GitHub gives no token":     {answer{403, "no"}, token, fine, nil, []string{"::warning", "GitHub's token: 403 Forbidden: no"}},
		"an answer without a token": {jwt, fine, fine, nil, []string{"::warning", "the answer has none"}},
		"a token of two lines":      {jwt, answer{body: `{"access_token":"a\n::x::"}`}, fine, nil, []string{"::warning", "the answer has none"}},
		"an answer that breaks off": {jwt, answer{status: 1}, fine, nil, []string{"::warning", "Claude's token"}},
		"an address that isn't one": {jwt, token, fine, map[string]string{"ACTIONS_ID_TOKEN_REQUEST_URL": ":"}, []string{"::warning", "GitHub's token"}},
		"a server that isn't there": {jwt, token, fine, map[string]string{"ACTIONS_ID_TOKEN_REQUEST_URL": "http://127.0.0.1:1/?"}, []string{"::warning", "GitHub's token"}},
	} {
		t.Run(name, func(t *testing.T) {
			printed, output, code, _ := run(t, c.github, c.exchange, c.message, c.change)
			if code != 0 || output != "" {
				t.Errorf("exit %d, output %q", code, output)
			}
			for _, s := range c.says {
				if !strings.Contains(printed, s) {
					t.Errorf("printed %q, without %q", printed, s)
				}
			}
		})
	}
}

func TestAnOutputThatCannotBeWritten(t *testing.T) {
	printed, _, code, _ := run(t, jwt, token, fine, map[string]string{"GITHUB_OUTPUT": "/nowhere/output"})
	if code != 1 || !strings.Contains(printed, "::error::") {
		t.Errorf("exit %d, printed %q", code, printed)
	}
}

// The workflow asks for the credits only for a reviewer, outside loom (reviews there outlast the token) and only when the setting is there, and act gets the subscription's
// token whenever it has no other.
func TestTheWorkflowFallsBackToTheSubscription(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/sandbox.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var w struct {
		Jobs map[string]struct {
			Steps []struct {
				ID, If, Run string
				Env         map[string]string
			}
		}
	}
	if err := yaml.Unmarshal(data, &w); err != nil {
		t.Fatal(err)
	}
	var condition, given string
	for _, s := range w.Jobs["act"].Steps {
		if s.ID == "credits" && s.Run == "go run ./cmd/api-credits" {
			condition = s.If
		}
		if s.Env["CLAUDE_CODE_OAUTH_TOKEN"] != "" {
			given = s.Env["CLAUDE_CODE_OAUTH_TOKEN"]
		}
	}
	if condition != "startsWith(inputs.step, 'review') && inputs.repository != 'loom' && env.CLAUDE_FEDERATION_RULE != ''" {
		t.Errorf("the credits are asked for if %q", condition)
	}
	if given != "${{ steps.credits.outputs.token || secrets.CLAUDE_CODE_OAUTH_TOKEN }}" {
		t.Errorf("act gets the token %q", given)
	}
}
