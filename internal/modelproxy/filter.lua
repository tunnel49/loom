-- The model proxy's request filter (docs/sandbox.md, "The model proxy"), run by Envoy for each
-- request to a messages endpoint. It forwards what the pinned Claude Code sends, none of which
-- makes Anthropic's servers reach out on the agent's behalf, and refuses the rest. `json` is
-- dkjson, which modelproxy.go puts in front of this file.

-- The beta values that the pinned Claude Code (images/agent/package.json) sends from the sandbox. Two
-- are rare: fallback-credit when it asks again after an answer the model refused to give, which only
-- changes how that is billed, and token-counting when it counts the tokens of a large file. A
-- new version may send others: its pull request adds them, once it is clear what they do.
local betas = {
  ["advanced-tool-use-2025-11-20"] = true,
  ["claude-code-20250219"] = true,
  ["context-management-2025-06-27"] = true,
  ["effort-2025-11-24"] = true,
  ["extended-cache-ttl-2025-04-11"] = true,
  ["fallback-credit-2026-06-01"] = true,
  ["interleaved-thinking-2025-05-14"] = true,
  ["mid-conversation-tool-changes-2026-07-01"] = true,
  ["oauth-2025-04-20"] = true,
  ["per-turn-control-2026-07-01"] = true,
  ["thinking-display-updates-2026-08-18"] = true,
  ["thinking-token-count-2026-05-13"] = true,
  ["token-counting-2024-11-01"] = true,
}

-- Raises an error for a beta value that isn't one of them.
local function check_betas(headers)
  for i = 0, headers:getNumValues("anthropic-beta") - 1 do
    for beta in headers:getAtIndex("anthropic-beta", i):gmatch("[^,%s]+") do
      if not betas[beta] then
        error({ why = "an unknown beta value (" .. beta .. ")" })
      end
    end
  end
end

-- Raises an error for a file in value, at any depth, that doesn't carry its own data.
local function check_files(value)
  if type(value) ~= "table" then
    return
  end
  local source = value.source
  -- A search result's source is a string, only a name.
  if type(source) == "table" and source.type ~= "base64" then
    error({ why = "a file that isn't in the request (a source of type " .. tostring(source.type) .. ")" })
  end
  for key, inner in pairs(value) do
    -- A tool call's input is the model's own, for a tool the agent runs. Anthropic uses no file in it.
    if key ~= "input" then
      check_files(inner)
    end
  end
end

-- Raises an error if a request must not be forwarded.
local function check(headers, body)
  check_betas(headers)
  local request = json.decode(body)
  for _, tool in pairs(request.tools or {}) do
    -- Claude Code's own tools have no type. Each that Anthropic defines has one.
    if tool.type then
      error({ why = "a tool with a type (" .. tostring(tool.type) .. "), which isn't a plain client tool" })
    end
  end
  check_files(request.messages)
end

function envoy_on_request(handle)
  local body = handle:body(true)
  local ok, err = pcall(check, handle:headers(), body:getBytes(0, body:length()))
  if not ok then
    -- Any other error comes from a body the decoder can't read.
    local why = type(err) == "table" and err.why or "a body that isn't uncompressed JSON"
    handle:logWarn("refused: " .. why)
    handle:respond({ [":status"] = "403" }, "Loom's model proxy refused the request: it has " .. why .. ".\n")
  end
end
