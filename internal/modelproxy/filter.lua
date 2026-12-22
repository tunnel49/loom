-- The model proxy's request filter (docs/sandbox.md, "The model proxy"), run by Envoy for each
-- request to a messages endpoint. It forwards what the pinned Claude Code sends, none of which
-- makes Anthropic's servers reach out on the agent's behalf, and refuses the rest. `json` is
-- dkjson, which modelproxy.go puts in front of this file.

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

-- Raises an error if a request with this body must not be forwarded.
local function check_body(body)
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
  local ok, err = pcall(check_body, body:getBytes(0, body:length()))
  if not ok then
    -- Any other error comes from a body the decoder can't read.
    local why = type(err) == "table" and err.why or "a body that isn't uncompressed JSON"
    handle:logWarn("refused: " .. why)
    handle:respond({ [":status"] = "403" }, "Loom's model proxy refused the request: it has " .. why .. ".\n")
  end
end
