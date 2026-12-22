-- The model proxy's request filter (docs/sandbox.md, "The model proxy"), run by Envoy for each
-- request to a messages endpoint. It forwards what the pinned Claude Code sends, none of which
-- makes Anthropic's servers reach out on the agent's behalf, and refuses the rest. `json` is
-- dkjson, which modelproxy.go puts in front of this file.

-- Why a request with this body is refused; nil if it isn't.
local function refusal(body)
  local request = json.decode(body)
  for _, tool in pairs(request.tools or {}) do
    -- Claude Code's own tools have no type. Each that Anthropic defines has one.
    if tool.type then
      return "a tool with a type (" .. tostring(tool.type) .. "); only client tools without one are forwarded"
    end
  end
end

function envoy_on_request(handle)
  local body = handle:body(true)
  local why = refusal(body:getBytes(0, body:length()))
  if why then
    handle:logWarn("refused: " .. why)
    handle:respond({ [":status"] = "403" }, "Loom's model proxy refused the request: " .. why .. ".\n")
  end
end
