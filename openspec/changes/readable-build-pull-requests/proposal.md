## Why

Whoever approves a pull request in which the factory built something has to learn there what will be different and why, without
knowing the code. Today the text doesn't say it. The factory puts the issue's title under What, and as the pull request's title too, cut
off when it has more than 60 characters. The Why is copied from the proposal of the Change that was built, which is written for
whoever builds it and is often long. When there is no Change, the Why only says which issue asks for it.

Two pull requests show it. [loom PR 803](https://github.com/tunnel49/loom/pull/803), built without a design, could only be followed by
someone who knew the code. In [loom PR 945](https://github.com/tunnel49/loom/pull/945) the What only repeated the title.

The pull requests of designs and decision records had the same fault. Since their agents write the title, the What and the Why
themselves, they can be followed as they are, such as [loom PR 960](https://github.com/tunnel49/loom/pull/960).

Task: [loom#985](https://github.com/tunnel49/loom/issues/985), part of
[loom#968](https://github.com/tunnel49/loom/issues/968).

## What Changes

- The agent of the Step `implement` hands back, beside its report, a title, a What and a Why for the pull request, as the agents of
  `propose` and `record` do. It knows what it really changed.
- The factory opens the pull request with them, whether or not the issue names a Change. The title is `feat: ` and the agent's,
  and is never cut.
- What holds for the texts of a design holds for these too. A title that is too long, or that holds `#` or `@`, is given back to the agent
  while it still runs. When a text is missing at the end, or the title can't be used, the Step fails, says why on the run page and
  opens nothing. What the agent wrote closes and mentions nothing, adds no link and doesn't keep ci from starting.
- The Why of the proposal is no longer copied, so the factory stops reading it for the pull request and handing it from job to job.

These stay as they are: the link to the issue and the last line that closes it, How with "Not archived" when the Change isn't archived,
Testing, the comment with the agent's report, the branch's name, the pull requests of `propose` and `record`, and the Step `fix`, which
leaves the title and description of the pull request it works on.

## What the agent is told

At the end of the instructions in `config/sandbox/implement.yaml`, word for word. What stands before it stays:

> Hand back, in the form you are asked for, your report and the title, What and Why of the pull request. They are for someone who has seen neither the code nor what you were asked to build:
>
> - title: what is true now that this is built, so that it makes sense when read alone
> - what: what is different now, in two or three sentences that say more than the title does
> - why: why that was needed, with what went wrong or was missing, in two or three sentences
>
> Go by what you really changed, also when you built only a part of what was asked. Take the reason from what you were told. If it gives none, say so in the why, and make none up. Leave out words that only someone who knows the code understands, or explain them.
>
> Write these three in plain text, and name no issue, pull request, person or address in them. If you changed no file, hand back the report alone.

## What comes out

The agent hands back the same form as for a design:

```json
{
  "report": "I built the command and its tests. The change left open what an empty file counts as, and I chose zero.",
  "pull_request": {
    "title": "words in a file are counted",
    "what": "A new command says how many words a file has. An empty file has none.",
    "why": "Writers have to open an editor to see how long a text is."
  }
}
```

The pull request then has the title `feat: words in a file are counted`, and its description begins:

```markdown
## What
A new command says how many words a file has. An empty file has none.

## Why
Writers have to open an editor to see how long a text is.

[tunnel49/loom-e2e#7](https://github.com/tunnel49/loom-e2e/issues/7) asks for it.
```

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-result`: adds "The pull request of a build says what and why" and removes "The pull request gives the change's reason", which it
  replaces. Modifies "The pull request follows the conventions", "No pull request without a title, a What and a Why that fit" and
  "An agent can correct its title while it runs". "An agent's What and Why act on nothing" names no step, so it holds for a build as it is written.
- `step-artifacts`: modifies "The act job hands back the step's patch", since the three texts of a build are handed on too.
- `implement-step`: adds "The implement step's agent says what changes and why".

## Impact

- `config/sandbox/implement.yaml`, `internal/prtext`, `internal/prepare`, `internal/act`, `internal/finalize` and `docs/sandbox.md`. No workflow
  file changes, and no other repository does: every repository that `implement` builds in uses this one definition.
- `pull-request: true` in a definition already asks the agent for the texts, holds the title to 54 characters while it runs, encrypts them
  and has finalize's first run check them. `feat: ` is as long as `docs: `, so the limit and the form (`internal/prtext`) fit a build too.
- Finalize's second run, which opens the pull request, takes the texts only for `propose` and `record` today, and always puts `docs: ` before the title.
- `implement` is the first definition with both `pull-request` and `test-folders`. The two work together. Tried with Claude Code 2.1.352 and a
  stand-in for the model: the hook ran after each turn, a title of 68 characters came back to the agent with "must NOT have more than 54
  characters (got 68)", and the run went on and took the next one.
- The commit message of the Step `fix` is still made from the issue's title and cut as before. It is the only text that is.
- The proposal's Why goes from prepare through the act job to finalize as `reason.md.sealed`. Nothing else uses that file.
- A failed Step pushes nothing, so the build can be started again at once.

By hand, once this is on `main`, since it takes the real model: someone who hasn't seen the code reads the next pull request of a build
with a design and the next one of a build without. They can follow both, and nobody has to rewrite them. The pull request that builds this
Change is still opened with the old text, since the factory runs from `main`.
