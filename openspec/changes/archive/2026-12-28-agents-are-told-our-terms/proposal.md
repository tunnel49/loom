## Why

The factory's agents are told our terms in another way than every other text writes them. Since
[loom#932](https://github.com/tunnel49/loom/pull/932) the conventions, the instructions for sessions and the decision records follow
`docs/glossary.md`: a Change with a capital is ours, and a change is any change. The factory's own instructions were left as they were. So the
Step `propose` is told to write "the OpenSpec change that the Task below names", and right after that it gets our conventions, which say what a
Change is. One message has Task with a capital and change without, and its agent can't tell from the word whether a Change or any change is meant.

Task: [loom#955](https://github.com/tunnel49/loom/issues/955), part of [loom#931](https://github.com/tunnel49/loom/issues/931).

## What Changes

What loom itself tells an agent writes Change and Step with a capital where it means ours. Only the case of letters changes. What an agent is
asked to do stays the same, and so does every form that it hands back. These texts have no American spelling to correct, and Story and Task have
their capitals already.

## What becomes what

These are all the places. Everything else in these files stays, comments included.

**The four prompts, in `config/sandbox/`**

- `prompt.md`: "You carry out one Step of a software factory", "says what the Step has to deliver" and "files that the Step doesn't need are
  missing".
- `prompt-answer.md`, `prompt-findings.md` and `prompt-tasks.md`: "You carry out one Step of a software factory". In `prompt-findings.md`, "what the
  change was meant to do" stays.

**The instructions, in `config/sandbox/`**

- `propose.yaml`: every "change" and "changes" that stands there as a word becomes "Change" and "Changes", 12 in all, since each means ours. The
  heading `## Change` and the paths `openspec/changes/` and `openspec/changes/archive/` stay, and so do "proposal, specs and task list" and "the whole
  task list".
- `split.yaml`: "a name for its OpenSpec Change" and "the names of the Changes that have to be done before it". The names of the fields, `change`
  among them, stay.
- `fix.yaml`: "The Change below is already built in this repository", "what is said about it after the Change" and "something other than the Change
  that was approved". In "your change puts right what the thread says" it is any change, and stays.
- `review-with-history.yaml`, in the paragraph on the discussion only: "something settled there that the Change doesn't mention" and "Where the
  discussion and the Change differ, the Change is what was approved". "The agent that wrote the change never saw" stays: that is the change in
  change.diff.

The instructions of `implement`, `discuss`, `record`, `review`, `review-general`, `review-second-model` and `trial` stay as they are. They name no
Change or Step of ours: a reviewer's "change in change.diff" is any change to files, and a task in `tasks.md` is OpenSpec's.

**The lines around the issue, in Go**

- `internal/prepare`: "The Task to write the OpenSpec Change … for", "The OpenSpec Change to build, …" and "which the Change above was written for".
- `internal/act`: "What a Story, a Task and a Change are, from the conventions of loom, …".

**What a form says of its parts**

- `internal/answers`, the form of the Step `fix`: "it asks for something other than the approved Change". "Your change puts right what the thread
  says" stays.
- `internal/prtext`, the form of `propose` and `record`, stays: "where the task left something open" means what the agent was asked to do. The
  issue of a `record` needn't be a Task.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "What loom tells an agent has our terms as the glossary has them".
- `propose-step`: modifies "The propose step writes the change that its Task names", "The propose step leaves decisions to a person", "The propose
  step's agent says what changes and why" and "The propose step goes by loom's definitions". Only the words that their scenarios quote change.
- `split-step`: modifies "The split step goes by loom's definitions", in the same way.

## New sentences

None. The scenarios of `propose-step` and `split-step` keep their sentences, and `agent-sandbox` is in prose.

## Impact

- The files above, and the tests in `internal/act`, `internal/prepare` and `internal/definition` that quote these words. Two tests in
  `internal/prepare/discuss_test.go` check that an agent is *not* told "OpenSpec change to build" or that the message begins with it. The first would
  pass with the old words whatever the agent is told, so it has to look for the new ones.
- Messages in the jobs' logs and on the run page stay: they aren't told to an agent. So do comments in code and in the YAML files.
- The rest of the specs' text and the pages in `docs/` follow when they are next worked on. No page in `docs/` quotes the words that change here, so none
  becomes wrong.
- The Change `only-cases-that-count`, not built yet, rewrites another passage of `split.yaml` and another requirement of `split-step`. Either can be
  built first.
