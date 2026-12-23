## How the findings come back

**Claude Code's own structured output** (`--json-schema`). It gives the model a tool that takes the findings, refuses
an answer in another form and tells the model why, and asks once more when the model forgets. The findings are then
in the last line of its output. Tried with the pinned 2.1.352 against a stand-in for the model: it needs no beta
value that the model proxy doesn't already forward.

Turned down: a file the agent writes in the workspace. That opens a path for writing, and nothing checks the form
until the agent has stopped.

Finalize checks the form again, since it trusts nothing from the act job.

## What the agent is told of the change

Prepare writes `change.diff` in the root of the files it packs: the commit against its parent. A pull request of the
factory is one commit, so that is the whole change. A file and not a part of the message, because a message can't be
longer than 128 KiB, the most Linux takes in one argument.

## The model

A field in the definition, with the full ID `claude-opus-5-6`. The alias `opus` would be whatever the pinned Claude
Code takes it to be.
