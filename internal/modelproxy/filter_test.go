package modelproxy_test

import (
	"net/http"
	"strings"
	"testing"
)

// refused sends each body, by name, to both endpoints, and checks that the proxy refuses it with an
// answer that says why, and that nothing reaches Anthropic.
func refused(t *testing.T, why string, header http.Header, bodies map[string]string) {
	t.Helper()
	a := standIn(t, "api.anthropic.com", answer("hello"))
	c := start(t, a)
	for name, body := range bodies {
		for _, path := range []string{"/v1/messages?beta=true", "/v1/messages/count_tokens"} {
			status, got := sendBody(t, c, "POST", path, header, body)
			if status != 403 || !strings.Contains(got, "Loom's model proxy") || !strings.Contains(got, why) {
				t.Errorf("%s to %s = %d %q, want it refused by Loom's model proxy, with %q", name, path, status, got, why)
			}
		}
	}
	for _, got := range a.requests() {
		t.Errorf("Anthropic got %s %s", got.RequestURI, got.body)
	}
}

// Scenario: A server tool (spec model-proxy).
func TestServerTool(t *testing.T) {
	t.Parallel()
	const client = `{"name":"Bash","description":"d","input_schema":{"type":"object"}}`
	refused(t, "a tool with a type", nil, map[string]string{
		"web search":          `{"tools":[{"type":"web_search_20250305","name":"web_search","max_uses":8}]}`,
		"web fetch":           `{"tools":[{"type":"web_fetch_20260318","name":"web_fetch"}]}`,
		"code execution":      `{"tools":[{"type":"code_execution_20260521","name":"code_execution"}]}`,
		"a type to come":      `{"tools":[{"type":"teleport_20270101","name":"teleport"}]}`,
		"after a client tool": `{"tools":[` + client + `,{"type":"web_search_20250305","name":"web_search"}]}`,
	})
}
