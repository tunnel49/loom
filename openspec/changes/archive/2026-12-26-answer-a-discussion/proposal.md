## Why

A person can comment on an issue, but nothing in the factory reads the comment and answers it. A question about a Task
waits until somebody looks it up, and what the factory needs to know about an idea is never asked. Reading a discussion and
answering it is the same work for every type of issue, so it is one step.

Task: [loom#478](https://github.com/tunnel49/loom/issues/478), part of
[loom#471](https://github.com/tunnel49/loom/issues/471).

## What Changes

- A step `discuss` in the sandbox. Its agent reads an issue, its discussion and the whole repository, changes nothing, and
  hands back an answer, or says that nothing needs one.
- An answer is a third kind of result, beside a patch and findings: `result: answer` in a step's definition. Finalize checks
  it and leaves it for the run's artifact `answer`, with the newest comment that the agent was given.
- A step that is given the discussion also gets the factory's own answers in it, told as the factory's, and the address of
  each comment. That holds for `review-with-history` too: "the second one, please" says nothing without the question.

## The definition

`config/sandbox/discuss.yaml` has `model: claude-opus-5-6`, `discussion: true`, `result: answer` and `readable: ["/"]`, and
opens nothing for writing. Its instructions are, word for word:

> Answer the discussion on the issue below, for the people who wrote in it.
>
> The comments that the factory wrote are your own earlier answers. The last of them names the comment up to which it had read. Take up what came after that comment, also when it stands above the answer. Use what is older to know what was said and settled.
>
> Hand back these four parts, in plain language and in at most 250 words together:
> - replies: what somebody asked, in a few words, and your reply
> - understood: what you take from the discussion that the issue's text doesn't say, so that a wrong reading is noticed
> - questions: what a person has to tell or decide before the work can go on, and neither the discussion nor the repository says, each with the option you suggest and why
> - open: what else isn't settled yet, and can wait
>
> Leave a part empty when there is nothing to say in it. Leave all four empty when nothing needs an answer, as after "thanks" or a remark between people.

`config/sandbox/prompt-answer.md` is the prompt of a step whose result is an answer, word for word:

> You carry out one step of a software factory: answering what people wrote on a GitHub issue. The message you get holds the issue and its discussion. You have no network, so links can't be opened.
>
> You work in a copy of the repository that you can read and not change. You can run things there, and `/tmp` is yours to write in. When you finish, the factory takes the answer you hand back, and nothing else you write, and makes it a comment on the issue. Nobody can answer questions while you work.
>
> A good result looks like this:
>
> - Everything in it is true. You looked it up in the repository, or it says that you aren't sure.
> - Someone who knows the issue and not the code understands it at the first reading.
> - It holds what people need to go on, and nothing to fill it out. An empty answer is a useful result.

## The answer

The agent hands back an object with four lists, all required. Each may be empty, no text in them may be, and other names
are refused. When all four are empty, nothing needs an answer.

```json
{
  "replies": [{"asked": "Does it count empty lines?", "reply": "Yes, as wc does."}],
  "understood": ["Only words count, not characters."],
  "questions": [{"question": "What about a missing file?", "suggestion": "Fail and name it, as the other commands do."}],
  "open": ["Whether it reads standard input."]
}
```

Finalize leaves `answer.json` in `UPLOAD_DIR`: the same four lists, `needed` (false when all are empty) and `read_to`, the
address of the newest comment that the agent was given, empty when it was given none.

## Capabilities

### New Capabilities

- `discuss-step`: what the discuss step's agent is asked for, what it is told and sees, and what it hands back.

### Modified Capabilities

- `agent-sandbox`: modifies "Every step's agent gets loom's prompt", "An issue can name the change to build", "A step after
  the build finds an archived change", "A step can be given its Task's discussion" and "Only what someone with Write in loom
  wrote in a discussion reaches an agent".
- `step-artifacts`: modifies "Every artifact is encrypted".
- `step-result`: adds "An answer is checked and shown" and "A run hands on its answer".

## Impact

- `config/sandbox/`, `internal/definition`, `internal/prepare`, `internal/act`, `internal/finalize`, `docs/sandbox.md` and
  `docs/factory-loop.md`.
- The factory's own answers are written by the flow of loom#479 with its job's own token, so as `github-actions[bot]`, which
  GraphQL calls `github-actions`, of the type `Bot`. Any workflow of a repository writes under that name. So an answer also
  begins with the mark `<!-- loom:answer`, and counts on loom's own issues only, where all workflows are loom's. The mark alone
  proves nothing, since anyone can copy it. No answer exists yet, and no other comment of loom's has the mark.
- GraphQL gives each comment's `url`, which is the address to use. `databaseId` is a 32-bit number, and the comments' numbers
  are larger than that.
- `read_to` can't come from the agent. The prepare job hands it on encrypted, and the act job passes it on unopened, as both
  do with the name of the change that a step builds (`change.md.sealed`).
- Claude Code holds the agent to the form, as it does for findings (`--json-schema`, and `structured_output` in its last line),
  and the agent gets the tools Bash and Read. Unlike a review, the step may go on with another model after a refusal, so it
  gets no `switchModelsOnFlag`. It hands on no report.
- The job output `result` is `answer`. In `finalize.yaml`, every sign-in as the App asks for `patch` or `findings`, so with an
  answer the job gets no token that can write.
- A build's reviewers are the steps whose result is `findings`, so a build doesn't run this one.
- An older comment that is edited after it was read isn't noticed by `read_to`.

By hand, after this:

- `.github/workflows/finalize.yaml` uploads `UPLOAD_DIR` as the artifact `answer` when the check's output `result` is
  `answer`, as it does for `review`. If the answer gets a package of its own in `internal/`, the list of paths in
  `sandbox.yaml` names it. Until then the answer is only on the run page.
- In `openspec/specs/glossary.md`, the word "patch" stands for the result of every step without findings. It gets the
  word "answer" beside it.

Left to [loom#479](https://github.com/tunnel49/loom/issues/479), whose flow runs the step, so that nothing uses it before:

- Writing the comment, and how it looks. It has to begin with the mark and to name `read_to`, since the next run's agent goes
  by it.
- Starting the step again when a comment came after `read_to`.
