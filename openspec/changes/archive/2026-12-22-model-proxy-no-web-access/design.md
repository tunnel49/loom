## Context

`docs/sandbox.md` planned a short filter in Envoy with three rules (no server tool, no
`mcp_servers`, no URL source) and a list of beta values. Checked against Anthropic's documentation
and against what the pinned Claude Code (2.1.352) sends to a stand-in, with the placeholder login
it gets in the sandbox, for five models, a subagent, an image, a PDF, a web search and structured
output:

- Its own tools have no `type` at all. Every tool that Anthropic defines has one
  ([tool reference](https://platform.claude.com/docs/en/agents-and-tools/tool-use/tool-reference)).
  Its `WebSearch` is a separate request with a `web_search_…` tool.
- Its images and PDFs have `base64` sources.
- It sends ten beta values, always the same ones or fewer.

## Decisions

**Allow what Claude Code sends, rather than list what is dangerous.** A tool has no `type`; a source
is `base64`; a beta value is one of the ten. A new server tool or kind of source is then refused
without a change here.

**No rule of its own for `mcp_servers`.** Anthropic's MCP connector needs a beta value that isn't
listed and a tool of type `mcp_toolset`, so the other two rules refuse it. The same goes for tools
defined in the middle of a conversation, whose beta value isn't listed either.

**A tool call's `input` isn't looked at.** It is whatever the model wrote for a client tool, and
Anthropic takes nothing from it. Refusing one would block the rest of that conversation, which
repeats it in every request.

**Envoy's Lua filter, with a vendored JSON decoder.** Envoy's `json_to_metadata` doesn't look inside
arrays, and an external service is what the design ruled out. The filter's own code is a page;
Lua has no JSON decoder, so [dkjson](http://dkolf.de/src/dkjson-lua.fsl/) 2.6 (MIT), which Envoy's
documentation uses in its example, is in the repository as it was published. Alternative: matching text in the body, which needs no decoder
but can't tell a tool's `type` from any other.

**The whole request is held until it is checked,** up to Anthropic's own limit of 32 MB. Answers are
still streamed.

## Risks / Trade-offs

- [A new Claude Code sends a new beta value, tool or source] → the proxy refuses it, says which in
  the answer and in its log, and the list is updated in the pull request that pins the new version.
