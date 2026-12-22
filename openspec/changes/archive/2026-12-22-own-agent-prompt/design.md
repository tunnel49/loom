## Context

What an agent is told comes from three places: this prompt (the same for every step), the step's
instructions with its issue, and the `CLAUDE.md` of the repo it works on.

## Goals / Non-Goals

**Goals:** a starting point that is good enough to run, short and easy to change.

**Non-Goals:** the best prompt. Runs will show what this one lacks.

## Decisions

1. **The prompt is written from what must be true of any step's result,** not from a list of rules:
   - It delivers what the step asked for, and only that: every change traces back to the request.
   - It fits where it lands: it reads like the code around it.
   - What it says about itself is true: the report agrees with the run's log.
   - The choices the agent made are visible: nothing in the patch surprises who read the report.
   - If it can't be done, that is the result: an empty patch, and a report of what stood in the way.
2. **It says only what the agent can't know otherwise,** such as that nobody answers questions. What
   the sandbox enforces, it leaves out.
3. **It is a file of its own, which act reads from loom's `main`,** as it reads the image's pin. Not
   a field of the definition, which would repeat it in each step.
4. **Claude Code stays, with less around the prompt.** `--system-prompt` replaces the built-in
   prompt, and `CLAUDE_CODE_DISABLE_GIT_INSTRUCTIONS=1` removes the git rules from the Bash tool's
   description and the text about commit attribution. Measured with 2.1.352 on a one-line prompt, a
   request goes from 17,700 characters to 9,600. What is left is mostly the tools' descriptions; no
   switch was found that shortens them.
5. **The repo's `CLAUDE.md` still reaches the agent.** It holds the repo's conventions,
   and nothing here changes how it gets there.
