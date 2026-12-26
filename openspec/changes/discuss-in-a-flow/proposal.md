## Why

A person can comment on a Task, and nothing in the factory answers. The step `discuss` reads a discussion and hands back an
answer, but the answer only gets as far as the page of its run, and every step of the factory runs in a Temporal flow. Until
a flow runs this one and puts its answer on the issue, the person who asked sees nothing of it.

Task: [loom#479](https://github.com/tunnel49/loom/issues/479), part of
[loom#471](https://github.com/tunnel49/loom/issues/471).

## What Changes

- A flow `discuss` in `build/` runs one round of the discussion on one of loom's own Tasks: it looks whether a person has
  written something that isn't answered yet, runs the step `discuss`, and writes the answer as a comment on the issue.
- A round runs beside the repository's other flows. It takes no lock, and waits only for another round of the same issue.

A flow lasts for one round and never waits for a person. Where the discussion stands is on the issue alone: each answer
names the comment up to which it had read, and what a person wrote after that one isn't answered yet. Nothing else keeps
track. So after a round that had nothing to say, or that failed, those comments still count as not answered, and the next
round looks at them again.

## The comments

An answer, in the order of its parts. A part that is empty is left out with its heading:

```markdown
<!-- loom:answer read-to: https://github.com/tunnel49/loom/issues/479#issuecomment-4711 -->
**The factory's agent answers.** ([run](https://github.com/tunnel49/loom/actions/runs/101))

**Does it count empty lines?**
Yes, as wc does.

**What I understood**
- Only words count, not characters.

**What I need to know**
1. What about a missing file?
   I suggest: Fail and name it, as the other commands do.

**Still open**
- Whether it reads standard input.
```

The agent's own text is made harmless and stays readable on a phone, so it isn't put in a code fence, whose lines don't wrap:

- a zero-width space (U+200B) goes after each `@`, between `#` and a digit, and after the `:` of `://`, as `defang` in
  `internal/finalize/archive.go` does, and also between `GH-` and a digit, which GitHub links as `#`. A backslash alone
  doesn't stop GitHub from reading a name after an `@`
- a backslash goes before each of `` \ ` * _ [ ] < > & ! | ~ # ``

After a round that failed:

```markdown
The factory couldn't answer this time: [the run](https://github.com/tunnel49/loom/actions/runs/202) says why. Another comment starts a new try.
```

It doesn't begin with `<!-- loom:answer`, so that nothing takes it for an answer, and it doesn't quote the reason, which can
hold words of the agent's.

## Capabilities

### New Capabilities

- `issue-discussion`: when the flow `discuss` runs a round, what the issue gets from it, and what happens when it fails.

### Modified Capabilities

- `change-build`: modifies "One build at a time per repository" and "A build survives the job that runs it", which say today
  that they hold for every flow.

## Impact

- `build/` and `docs/factory-loop.md`. No workflow file changes in this change, and no App gets a new right.
- **Built after the change `answer-a-discussion`,** which brings the step. Its run hands on the artifact `answer` with the file
  `answer.json`, which isn't encrypted:

  ```json
  {
    "replies": [{"asked": "Does it count empty lines?", "reply": "Yes, as wc does."}],
    "understood": ["Only words count, not characters."],
    "questions": [{"question": "What about a missing file?", "suggestion": "Fail and name it, as the other commands do."}],
    "open": ["Whether it reads standard input."],
    "needed": true,
    "read_to": "https://github.com/tunnel49/loom/issues/479#issuecomment-4711"
  }
  ```

  `needed` is false when all four lists are empty. `read_to` is the newest comment that the agent was given, which can be
  newer than the one that the round began with, since the step reads the discussion itself.
- Whose comments count is the same as for the step's agent, or a round would start for a comment that the agent never sees.
  `internal/prepare` has that rule (`discussion.go`, and `roleOf` and `writes` in `issue.go`). `build/` is a Go module of its
  own and needs a small copy.
- GitHub's API, all with the job's own token, which has `issues: write` in loom already and nowhere else:
  - GraphQL gives the issue's comments, 100 at a time, each with `url`, `body`, `createdAt`, `lastEditedAt` and the `login` and
    `__typename` of `author` and `editor`. A bot's login has no `[bot]` there: `github-actions`, of the type `Bot`.
  - `GET /repos/tunnel49/loom/collaborators/<login>/permission` gives `role_name`: `write`, `maintain` and `admin` count.
  - The number that ends a comment's address, `#issuecomment-<number>`, is its ID in the REST API. A newer comment has a
    higher one, also when the comment that an answer names is deleted.
  - `POST /repos/tunnel49/loom/issues/comments/<ID>/reactions` with `{"content": "eyes"}` sets 👀. Doing it twice sets one.
  - `POST /repos/tunnel49/loom/issues/<number>/comments` writes a comment. Doing it twice writes two.
- The job's own run is `GITHUB_SERVER_URL`, `GITHUB_REPOSITORY` and `GITHUB_RUN_ID` in its environment. GitHub sets them.
- What `build/` does today with every flow, and what differs for a round:
  - A job takes the repository's name for its Task Queue, first finishes any flow that is open on it, and `await` reads the
    repository back from the queue's name. A round needs a Task Queue of its own for each issue.
  - Every flow is registered with the lock (`Locking`).
  - A job that finds an open flow of the name it was asked for takes that one's end for its own. A round that is open may have
    read the issue before the newest comment was there, so a round's job starts one of its own after it.
- A round's label, type and state are looked at once, when it starts.
- Claude's limit isn't waited for, as in the flows `propose`, `record` and `fix`. The person is told that the round failed.
- The sandbox runs one step at a time for the whole factory, so a round can wait there until another repository's step has
  ended. That is accepted for now, and counts towards the step's 2 hours.
- When a job is lost, nobody is told until the next comment or a start by hand goes on with its round.

By hand, after this, in `.github/workflows/`. Until then a round starts from the form alone:

- `build.yaml`: its `concurrency` group is the repository, so GitHub would have a round wait for a build. The flow `discuss`
  gets a group of its own for each issue, with `queue: max` as now.
- `start-task.yaml`: a new comment (`issue_comment`, `created`) starts the flow `discuss`, when the issue is an open Task with
  the label `loom:active` and no pull request, and the comment is by no bot and by someone with Write in loom. The mention
  `@claude` isn't asked for. What the job's own token writes starts no workflow, so the factory doesn't answer itself.
- `finalize.yaml`: uploads the artifact `answer`, which `answer-a-discussion` leaves to a person too. Without it every round
  fails after its step.

Not in this change: other types of issue than Tasks, issues in other repositories, taking `chat` away
([loom#520](https://github.com/tunnel49/loom/issues/520)), and reminding a person who doesn't answer.
