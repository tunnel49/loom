## Decisions

**The fixed question goes through Claude Code, with no tools.** That tries everything the real agent
needs: the pinned CLI, its variables, the socket under gVisor, the proxy's rules, the token and
Anthropic. Alternative: a raw request for a token count, which uses nothing of the subscription but
shows nothing about Claude Code, and the image has no program to send it with.

**The proxy runs only while the step's command does.** The container that makes the patch doesn't
need the model.

**The workspace group is group 0 in the agent's container.** Found by the first test here: as soon as
a socket is mounted, the agent can no longer write its workspace. runsc then drops all but the first
group of the gofer, the process that opens the agent's files (`runsc/cmd/gofer.go`, "Drop all
supplementary groups"), and the workspace group was one of the others. As group 0 it is the gofer's
own. The agent gains nothing by it: the image is read-only and it has no capabilities. Alternative:
DirectFS on, which ADR 0015 decided against.
