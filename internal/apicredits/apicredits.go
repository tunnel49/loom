// Package apicredits gets a job of a GitHub Actions workflow a token for Claude's API that the plan's monthly API credits pay
// for. No key is stored: Anthropic trusts GitHub's token of the job (Workload Identity Federation). When there is no such
// token, or nothing left to pay with, the job goes on with the subscription.
package apicredits

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// audience is whom GitHub's token is for. The federation rule in Claude's Console names it too.
const audience = "https://api.anthropic.com"

// question is the smallest request there is, to the cheapest model: Anthropic says only in an answer that nothing is left.
const question = `{"model":"claude-haiku-5-5","max_tokens":1,"messages":[{"role":"user","content":"1"}]}`

var client = &http.Client{Timeout: 30 * time.Second}

var annotation = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")

// Main writes token=<token> to GITHUB_OUTPUT when the credits can pay, and nothing when they can't: the run page then says
// why. api is where Claude's API answers. It gives the job's exit code, which is 1 only when GITHUB_OUTPUT can't be written.
func Main(api string, getenv func(string) string, out io.Writer) int {
	token, err := signIn(api, getenv)
	if err != nil {
		fmt.Fprintf(out, "::warning title=Paid by the subscription::Signing in for the API credits failed: %s\n", annotation.Replace(err.Error()))
		return 0
	}
	fmt.Fprintf(out, "::add-mask::%s\n", token)
	if err := send("POST", api+"/v1/messages", token, question, nil); err != nil {
		fmt.Fprintf(out, "::notice title=Paid by the subscription::The API credits can't pay: %s\n", annotation.Replace(err.Error()))
		return 0
	}
	f, err := os.OpenFile(getenv("GITHUB_OUTPUT"), os.O_APPEND|os.O_WRONLY, 0)
	if err == nil {
		_, err = fmt.Fprintf(f, "token=%s\n", token)
		f.Close()
	}
	if err != nil {
		fmt.Fprintf(out, "::error::%s\n", annotation.Replace(err.Error()))
		return 1
	}
	fmt.Fprintln(out, "::notice title=Paid by the API credits::This Step uses the plan's monthly API credits, and none of its weekly limit.")
	return 0
}

// signIn exchanges GitHub's token of this job for one of Claude's API.
func signIn(api string, getenv func(string) string) (string, error) {
	var github struct{ Value string }
	address := getenv("ACTIONS_ID_TOKEN_REQUEST_URL") + "&audience=" + url.QueryEscape(audience)
	if err := send("GET", address, getenv("ACTIONS_ID_TOKEN_REQUEST_TOKEN"), "", &github); err != nil {
		return "", fmt.Errorf("GitHub's token: %w", err)
	}
	// A map of strings can always be written as JSON.
	body, _ := json.Marshal(map[string]string{
		"grant_type":         "urn:ietf:params:oauth:grant-type:jwt-bearer",
		"assertion":          github.Value,
		"federation_rule_id": getenv("CLAUDE_FEDERATION_RULE"),
		"organization_id":    getenv("CLAUDE_ORGANIZATION"),
		"workspace_id":       getenv("CLAUDE_WORKSPACE"),
	})
	var claude struct {
		Token string `json:"access_token"`
	}
	if err := send("POST", api+"/v1/oauth/token", "", string(body), &claude); err != nil {
		return "", fmt.Errorf("Claude's token: %w", err) //nolint:staticcheck // Claude is a name
	}
	// More than one line would be more than one command to GitHub.
	if claude.Token == "" || strings.ContainsAny(claude.Token, "\r\n") {
		return "", fmt.Errorf("Claude's token: the answer has none") //nolint:staticcheck // Claude is a name
	}
	return claude.Token, nil
}

// send sends one request and reads its answer into answer, unless that is nil. An answer other than 200 is an error with the
// service's own words.
func send(method, address, token, body string, answer any) error {
	req, err := http.NewRequest(method, address, bytes.NewReader([]byte(body)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Anthropic-Version", "2023-06-01")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %.500s", res.Status, data)
	}
	if answer == nil {
		return nil
	}
	return json.Unmarshal(data, answer)
}
