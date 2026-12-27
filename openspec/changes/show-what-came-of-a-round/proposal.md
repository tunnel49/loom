## Why

Someone who comments on a Task gets 👀 on the comment, and then sees nothing for some minutes. Nothing on the issue leads to
the run that works on the answer. And once the round is over, the 👀 look the same whether the comment was answered, needed no
answer or got none because the round failed. The first person who used it asked exactly that, on
[loom#522](https://github.com/tunnel49/loom/issues/522).

Task: [loom#865](https://github.com/tunnel49/loom/issues/865), part of
[loom#471](https://github.com/tunnel49/loom/issues/471).

## What Changes

- As soon as the step's run is started, the flow `discuss` writes a placeholder on the issue that links that run.
- The answer is still a comment of its own, written after the placeholder, which is then deleted. Turning the placeholder into
  the answer would be one write less, but GitHub notifies nobody of an edited comment.
- When the round fails, the placeholder stays: it is edited to say, with ❌, that the factory couldn't answer and what went
  wrong.
- The comment with 👀 gets a second reaction when the round ends: 👍 for answered, ❤ for read with nothing to answer, 😕 for
  failed. GitHub has eight reactions, and neither a check mark nor a warning sign is among them.

## The comments

The placeholder:

```markdown
The factory's agent is working on an answer: [its run](https://github.com/tunnel49/loom/actions/runs/101).
```

After a round that failed, in the placeholder's place, or as a new comment when there is no placeholder:

```markdown
❌ The factory couldn't answer: the agent's run failed. [Its run](https://github.com/tunnel49/loom/actions/runs/101) and [the flow's](https://github.com/tunnel49/loom/actions/runs/202) say more. Another comment starts a new try.
```

Without a run of the step, only the flow's is linked. What went wrong is one of these, chosen by the flow:

- `the issue or its comments couldn't be read`
- `the agent's run couldn't be started`
- `the agent's run failed`
- `the agent's run took longer than 2 hours`
- `Claude's limit is used up`
- `the agent's answer couldn't be read`
- `GitHub didn't take the answer`
- `the round was cancelled`
- `something else went wrong`, for what none of these fits

The message that the flow itself got is never quoted there, since it can hold words of the agent's. It stays on the run page.
Neither comment begins with `<!-- loom:answer`, so nothing takes it for an answer, and the step's agent isn't told of it.

## Capabilities

### Modified Capabilities

- `issue-discussion`: adds "A placeholder links the run that works on the answer", and modifies "👀 shows that a round works
  on a comment" and "A round that fails says so on the issue".

## Impact

- `build/` and `docs/factory-loop.md`. No workflow file changes, and no App gets a new right: the job's own token has
  `issues: write` in loom, which covers all of this.
- GitHub's API:
  - `PATCH /repos/tunnel49/loom/issues/comments/<ID>` with `{"body": "…"}` edits a comment, and `DELETE` on the same address
    deletes it. Both answer 404 when somebody has deleted it before.
  - `POST /repos/tunnel49/loom/issues/comments/<ID>/reactions` takes `+1` for 👍, `heart` for ❤ and `confused` for 😕. Doing
    it twice sets one.
- The placeholder is there to show what goes on, and so are the reactions at the end. When GitHub refuses one of them, the
  round goes on and ends as it would have, with a warning on the run page.
- What a round needs to remember, such as the placeholder's ID, it keeps in the flow, since the flow outlives the job that
  runs it.
- When the job that runs the flow is lost, nothing is marked at that moment: the placeholder stays and links the step's run.
  The next job for the issue finishes the round, as today, and with it the placeholder and the reaction.

Not in this change: taking the 😕 away when the same comment is answered in a later round, which only a start by hand does.
A new comment has reactions of its own.
