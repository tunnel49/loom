## Why

A person who opens the pull request of a design has to learn there what gets approved and why. Today the text doesn't say it. The
factory puts the Task's title into a fixed sentence, so [loom PR 903](https://github.com/tunnel49/loom/pull/903) was opened with
the What "The OpenSpec change that the Task A Task says what it assumes, instead of not being filed names." Its Why said only that
a Task names the change. Its title was cut in the middle: "docs: propose a Task says what it assumes, instead of not…".

Six pull requests had this text (731, 732, 733, 898, 900 and 903), and all of them had to be rewritten by hand. The pull requests
of decision records come from the same template and have the same fault.

The template leaves out the agent's words on purpose: the description becomes the commit message on `main`, and there a closing
word before an issue's number closes that issue, wherever it stands. A pull request that builds a change takes its Why from the
approved proposal. A design can't do the same, since nobody has approved its text yet.

Task: [loom#905](https://github.com/tunnel49/loom/issues/905), part of
[loom#626](https://github.com/tunnel49/loom/issues/626).

## What Changes

- The agents of the steps `propose` and `record` hand back, beside their report, a title, a What and a Why for the pull request.
- The factory opens the pull request with them. It never cuts the title, and makes sure that nothing the agent wrote closes or
  mentions an issue, a pull request or a person, neither in the pull request nor in its commit on `main`.
- A title that is too long, or that holds `#` or `@`, is given back to the agent while it still runs, with the reason, and the agent
  corrects it. So a finished design isn't lost to a few characters.
- As the last resort, when a text is still missing or the title can't be used as it is, the step fails, says why and opens nothing.

What merging does stays the same: it approves a design and leaves its Task open, and it makes a decision and closes its issue.

## What the agents are told

At the end of the instructions in `config/sandbox/propose.yaml`, word for word. What stands before it stays:

> Hand back, in the form you are asked for, your report and the title, What and Why of the pull request. They are for someone who has read neither the Task nor the change:
>
> - title: what will be true once the change is built, so that it makes sense when read alone
> - what: what will be different once the change is built, in two or three sentences
> - why: why that is needed, with what went wrong or was missing, in two or three sentences
>
> Write these three in plain text, and name no issue, pull request, person or address in them. If you wrote no change, hand back the report alone.

At the end of the instructions in `config/sandbox/record.yaml`, word for word. What stands before it stays:

> Hand back, in the form you are asked for, your report and the title, What and Why of the pull request. They are for someone who has read neither the issue nor the record:
>
> - title: the decision, as a statement that makes sense when read alone
> - what: what holds from now on, in two or three sentences
> - why: what made a decision necessary and why it is this one, as far as the issue says, in two or three sentences
>
> Write these three in plain text, and name no issue, pull request, person or address in them. If you wrote no record, hand back the report alone.

## What they hand back

```json
{
  "report": "I wrote the change. The Task left open what an empty file counts as, and I chose zero.",
  "pull_request": {
    "title": "words in a file are counted",
    "what": "A new command says how many words a file has. An empty file has none.",
    "why": "Writers have to open an editor to see how long a text is."
  }
}
```

`report` is required. `pull_request` is left out by an agent that changed nothing, and has all three texts otherwise, none of them
empty. `title` comes without `docs: ` and has at most 54 characters, since the check `pr-title` allows 60 with it.

The description of a design is then as below. How, Testing and the last line stay as they are today, and so does the link to the
page of the design:

```markdown
## What
A new command says how many words a file has. An empty file has none.

Listen to the design: https://tunnel49.github.io/starling/loom-e2e-7.html (the page comes a few minutes after this pull request).

## Why
Writers have to open an editor to see how long a text is.

[tunnel49/loom-e2e#7](https://github.com/tunnel49/loom-e2e/issues/7) is the Task. Merging this pull request approves the change to be built. The Task stays open until the pull request that builds the change is merged.
```

For a record, the last paragraph of the Why is: "[tunnel49/loom-e2e#9](…) is the issue that settles this. Merging this pull request
makes the decision."

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-result`: modifies "The pull request follows the conventions", "A proposal's pull request leaves its Task open" and "A
  record's pull request makes the decision". Adds "The pull request of a design or a record says what and why", "No pull request
  without a title, a What and a Why that fit", "An agent can correct its title while it runs" and "An agent's What and Why act on
  nothing".
- `step-artifacts`: modifies "The act job hands back the step's patch", since the three texts are handed on beside the report.
- `propose-step`: adds "The propose step's agent says what changes and why".
- `record-step`: adds "The record step's agent says what is decided and why".

## New sentences

None. The new scenario in `propose-step` uses sentences that the glossary has.

## Impact

- `config/sandbox/propose.yaml`, `config/sandbox/record.yaml`, `internal/definition`, `internal/act`, `internal/finalize` and
  `docs/`. No workflow file changes: the act job's files are uploaded and downloaded as a whole.
- The step `fix` already hands back its report as a part of a form, with `answers: true` in its definition and Claude Code's
  `--json-schema`. This works the same way, and the schema holds the title's limits: `minLength` 1, `maxLength` 54 and the pattern
  `^[^#@]*$`. Tried with Claude Code 2.1.358 and a stand-in for the model: a title of 68 characters came back as an error, "must NOT
  have more than 54 characters (got 68)", one with `#1` as "must match pattern", and the run went on and took the third title.
- The schema can't say everything. It doesn't know whether files were changed, so an agent that changed some and hands back no texts
  isn't stopped there, and neither is a title with `GH-1` or an address. The factory checks all of it afterwards.
- The texts are encrypted like the report. Their key has to be made before the agent starts, as the report's is: the job's sign-in
  to Google Cloud runs out after five minutes.
- GitHub reads the same text in two ways: the description as Markdown, and the commit message as it is written. In a commit message,
  backslashes and code marks stop nothing. In a description, `&#35;1` and `\#1` can become a reference. A zero-width space can get lost
  on its way into GitHub's text, and written as `&#8203;` it is an entity in the description but plain characters, with a `#` before
  a number, in the commit message. So what breaks a reference has to be there in both, such as an ordinary space after the `#`.
- `harmless` in `build/discuss.go` lists the forms that GitHub links: `#1`, `GH-1` in any case, `owner/repo/issues/1`, `@name`,
  `://` and `www.`. It also leaves out characters that nobody sees, which could hide one of these. `build/` is a Go module of its
  own that `internal/` can't use, and that function writes `&#8203;`, which is right for a comment and wrong here.
- A line `---` in a description is dangerous too: the merge workflow drops everything after the last one, footers included.
- The report stays where it is, in a comment and a code fence, and nowhere in the description.
- The branch still has its name from the issue's title.
- Not in it: the type `spec` in place of `docs` ([loom#628](https://github.com/tunnel49/loom/issues/628)), and the pull requests of
  the steps `implement` and `fix`, whose titles still come from the issue's title.

By hand, once this is on `main`, since it takes the real model: read the title, What and Why of the next design that the factory
puts up for approval. Nobody should have to rewrite them.
