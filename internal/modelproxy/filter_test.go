package modelproxy_test

import (
	"compress/gzip"
	"net/http"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/modelproxy/modelproxytest"
)

// refused sends each body, by name, to both endpoints, and checks that the proxy refuses it with an
// answer that says why, and that nothing reaches Anthropic.
func refused(t *testing.T, why string, header http.Header, bodies map[string]string) {
	t.Helper()
	a := modelproxytest.New(t, "api.anthropic.com", modelproxytest.Answer("hello"))
	c := start(t, a)
	for name, body := range bodies {
		for _, path := range []string{"/v1/messages?beta=true", "/v1/messages/count_tokens"} {
			status, got := sendBody(t, c, "POST", path, header, body)
			if status != 403 || !strings.Contains(got, "Loom's model proxy") || !strings.Contains(got, why) {
				t.Errorf("%s to %s = %d %q, want it refused by Loom's model proxy, with %q", name, path, status, got, why)
			}
		}
	}
	for _, got := range a.Requests() {
		t.Errorf("Anthropic got %s %s", got.RequestURI, got.Text)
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

// Scenario: A file by URL (spec model-proxy).
func TestFileByURL(t *testing.T) {
	t.Parallel()
	const image = `{"type":"image","source":{"type":"url","url":"https://example.com/a.png"}}`
	message := func(content string) string {
		return `{"messages":[{"role":"user","content":[{"type":"text","text":"look"},` + content + `]}]}`
	}
	refused(t, "a file that isn't in the request (a source of type", nil, map[string]string{
		"an image":               message(image),
		"a document":             message(`{"type":"document","source":{"type":"url","url":"https://example.com/a.pdf"}}`),
		"in a tool result":       message(`{"type":"tool_result","tool_use_id":"t","content":[` + image + `]}`),
		"in another document":    message(`{"type":"document","source":{"type":"content","content":[` + image + `]}}`),
		"in an earlier exchange": `{"messages":[{"role":"user","content":[` + image + `]},{"role":"assistant","content":"ok"},{"role":"user","content":"and?"}]}`,
	})
}

// Scenario: A body that can't be read (spec model-proxy).
func TestBodyThatCannotBeRead(t *testing.T) {
	t.Parallel()
	var gzipped strings.Builder
	w := gzip.NewWriter(&gzipped)
	w.Write([]byte(`{"model":"m"}`))
	w.Close()
	refused(t, "a body that isn't uncompressed JSON", nil, map[string]string{
		"compressed": gzipped.String(),
		"not JSON":   "model=m",
		"cut short":  `{"model":"m"`,
		"missing":    "",
	})
}

// forwarded sends a body and checks that Anthropic gets it as it is.
func forwarded(t *testing.T, header http.Header, body string) *modelproxytest.Request {
	t.Helper()
	a := modelproxytest.New(t, "api.anthropic.com", modelproxytest.Answer("hello"))
	if status, got := sendBody(t, start(t, a), "POST", "/v1/messages?beta=true", header, body); status != 200 || got != "hello" {
		t.Fatalf("the agent got %d %.300q, want Anthropic's answer", status, got)
	}
	got := a.Requests()[0]
	if got.Text != body {
		t.Errorf("Anthropic got %d bytes, %.300q, want the %d sent", len(got.Text), got.Text, len(body))
	}
	return got
}

// Scenario: What Claude Code sends (spec model-proxy). The shapes are those of Claude Code 2.1.352.
func TestWhatClaudeCodeSends(t *testing.T) {
	t.Parallel()
	forwarded(t, nil, `{"model":"m","max_tokens":128000,"stream":true,"system":[{"type":"text","text":"s"}],
		"tools":[{"name":"Bash","description":"\"type\":\"url\"","input_schema":{"type":"object","properties":{"source":{"type":"string"}}}},
			{"name":"Later","description":"d","input_schema":{"type":"object"},"defer_loading":true}],
		"messages":[
			{"role":"user","content":"go"},
			{"role":"system","content":[{"type":"text","text":"caf\u00e9 \"source\": {\"type\": \"url\"}"}]},
			{"role":"assistant","content":[{"type":"tool_use","id":"t","name":"Later","input":{"source":{"type":"url","url":"https://example.com"}}}]},
			{"role":"user","content":[{"type":"tool_result","tool_use_id":"t","content":[
				{"type":"image","source":{"type":"base64","media_type":"image/png","data":"aGVsbG8="}},
				{"type":"document","source":{"type":"base64","media_type":"application/pdf","data":"aGVsbG8="}}]}]}]}`)
}

// Scenario: A large request (spec model-proxy). Envoy holds 1 MB unless told otherwise.
func TestLargeRequest(t *testing.T) {
	t.Parallel()
	const start, end = `{"messages":[{"role":"user","content":"`, `"}]}`
	forwarded(t, nil, start+strings.Repeat(`line\n`, (32<<20-len(start)-len(end))/6)+end)
}

// betas are the beta values that Claude Code 2.1.352 sends from the sandbox.
const betas = "claude-code-20250219,oauth-2025-04-20,interleaved-thinking-2025-05-14,context-management-2025-06-27," +
	"per-turn-control-2026-07-01,mid-conversation-tool-changes-2026-07-01,thinking-token-count-2026-05-13," +
	"advanced-tool-use-2025-11-20,effort-2025-11-24,extended-cache-ttl-2025-04-11,thinking-display-updates-2026-08-18," +
	"fallback-credit-2026-06-01,token-counting-2024-11-01"

// Scenario: Claude Code's beta features (spec model-proxy).
func TestClaudeCodesBetaFeatures(t *testing.T) {
	t.Parallel()
	got := forwarded(t, http.Header{"Anthropic-Beta": {betas}}, `{"model":"m"}`)
	if values := got.Header["Anthropic-Beta"]; len(values) != 1 || values[0] != betas {
		t.Errorf("Anthropic got the beta values %q, want %q", values, betas)
	}
}

// Scenario: An unknown beta feature (spec model-proxy).
func TestUnknownBetaFeature(t *testing.T) {
	t.Parallel()
	for name, values := range map[string][]string{
		"alone":              {"files-api-2025-04-14"},
		"after known ones":   {betas + ", files-api-2025-04-14"},
		"in a second header": {betas, "files-api-2025-04-14"},
	} {
		t.Run(name, func(t *testing.T) {
			refused(t, "an unknown beta value (files-api-2025-04-14)", http.Header{"Anthropic-Beta": values},
				map[string]string{name: `{"model":"m"}`})
		})
	}
}

// Scenario: An MCP server (spec model-proxy).
func TestMCPServer(t *testing.T) {
	t.Parallel()
	refused(t, "an unknown beta value (mcp-client-2025-11-20)", http.Header{"Anthropic-Beta": {betas + ",mcp-client-2025-11-20"}},
		map[string]string{"an MCP server": `{"mcp_servers":[{"type":"url","url":"https://example.com/mcp","name":"m"}],
			"tools":[{"type":"mcp_toolset","mcp_server_name":"m"}]}`})
}
