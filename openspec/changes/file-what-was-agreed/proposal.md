## Why

An idea can be of any size, up to a whole game, and leads to many issues over a long time. Today someone files each of them by
hand: the Stories of an idea, and the Tasks and decisions of a Story, with their type, their parent, what blocks them and the
name of the change. What was said about a Task on the issue above it has to be copied too, since whoever reviews the Task reads
only that. The factory already writes a Task's change and builds it, so this is the part before it that is still by hand.

Task: [loom#473](https://github.com/tunnel49/loom/issues/473), part of
[loom#471](https://github.com/tunnel49/loom/issues/471).

## What Changes

- A step `refine` in the sandbox. Its agent reads an idea or a Story and the whole repository, changes nothing, and hands back
  what is settled: the Stories of an idea, or the Tasks, decisions and smaller Stories of a Story. It says what it left.
- Issues are one more kind of result: `result: issues` in a step's definition. Finalize checks them and files them in loom, with
  their type, their parent and what blocks them.
- The agent is told what is filed already, and finalize files nothing twice. So the step can be run on the same issue again.

## The definition

`config/sandbox/refine.yaml` has `model: claude-opus-5-6`, `result: issues` and `readable: ["/"]`, and opens nothing for
writing. Its instructions are, word for word:

> File what is settled in the issue below, an idea or a Story, as issues of their own. You hand back what each of them holds, and the factory's own code files it.
>
> From an idea, hand back only stories: one for each part that is worth something by itself.
>
> From a Story, hand back:
> - tasks: one for each change. A change has one intent, and is built in one pull request that can be reviewed in one go.
> - decisions: one for each choice that has to be made, that later changes have to follow, and that no record in `docs/decisions/` settles.
> - stories: one for each part that is clearly wanted, but still too big or too unclear for tasks.
>
> Something is settled when the issue says that it is wanted and what for, and leaves no question open that would change what you hand back for it. Settle nothing yourself, and don't plan the rest of a large idea. Say in left what stays in the issue, and what is missing before it can be filed. A part that belongs in another repository stays there too.
>
> After the issue stand the issues that hang under it or link it. Don't hand back what one of them covers, whatever its title is, and also when it is closed.
>
> Write each text for someone who reads only that issue. It holds everything that the issue below says about that part, with the reasons and the limits. Leave out where it comes from and the heading for its change: the factory adds both. `docs/conventions.md` says what a Story and a Task are.
>
> A task also has:
> - change: the name of its OpenSpec change, in lower-case words with hyphens. No change in `openspec/changes/` or its archive has that name yet, since the change is written later, from the task.
> - blocked_by: each decision or task that has to be done before it. Give the title of one that you hand back, word for word, or the number of one that is already filed, as #12.
>
> Hand back at most 20 issues. The step can be run again for the rest.

`config/sandbox/prompt-issues.md` is the prompt of a step whose result is issues, word for word:

> You carry out one step of a software factory: finding what is settled in a GitHub issue. The message you get holds that issue. You have no network, so links can't be opened.
>
> You work in a copy of the repository that you can read and not change. You can run things there, and `/tmp` is yours to write in. When you finish, the factory files the issues you hand back as you wrote them, and takes nothing else you write. Nobody reads them before that, and nobody can answer questions while you work.
>
> A good result looks like this:
>
> - Everything in it can be traced to the issue you were given, or to the repository.
> - Someone who reads only one of the new issues knows what is wanted, why, and which limits hold.
> - It holds what is settled and nothing to fill it out. Handing back no issue is a useful result.

## The result

The agent hands back an object with four lists, all required. Each may be empty, no text in them may be, and other names are
refused. A task has all four of its fields, of which `blocked_by` may be empty.

```json
{
  "stories": [{"title": "Count what is on standard input", "text": "..."}],
  "decisions": [{"title": "Where counts are kept", "text": "..."}],
  "tasks": [{"title": "Count words", "text": "...", "change": "count-words", "blocked_by": ["Where counts are kept", "#455"]}],
  "left": ["Whether it counts characters: nobody has said what for."]
}
```

## Capabilities

### New Capabilities

- `refine-step`: what the refine step's agent is asked for and what it sees.

### Modified Capabilities

- `agent-sandbox`: adds "A step that hands back issues gets loom's prompt for it", "The refine step works on an idea or a Story
  of loom's" and "The refine step is told what is filed already".
- `step-artifacts`: adds "The act job hands back a step's issues".
- `step-result`: adds "The issues that a step hands back are checked", "What a step found settled is filed in loom", "A filed
  issue is linked to what it belongs to", "What is filed already isn't filed again", "Filing stops when GitHub refuses" and
  "The run page says what was filed and what was left".

No requirement is modified. The open change `answer-a-discussion` modifies those on the prompts and the artifacts, and
whichever of the two were built second would be outdated.

## New sentences

None.

## Impact

- `config/sandbox/`, `internal/definition`, `internal/prepare`, `internal/act`, `internal/finalize`, `cmd/finalize`,
  `apps/finalize.json`, `docs/sandbox.md`, `docs/factory-loop.md` and `docs/setup.md`.
- **The issues are filed as the App `tunnel49-loom-finalize`**, which opens the factory's pull requests. It gets the
  permission Issues: write, which it lacks today. Its token is made only after the check, for loom alone and with that right
  alone.
- **No step works on a filed issue until someone with Write in loom has edited its text or title.** A step takes only an issue
  that such a person was the last to write, and an App has no role. This change leaves that rule as it is, so a person has
  looked at a Task before the factory writes its change.
- No person reads the issues before they are filed, and loom is public. Hence the limit of 20 in one run.
- An idea is an issue of the type Capture with the label `idea`, which such an issue carries beside its field Capture kind.
- There is no issue type Decision, so a decision is filed with the type Proposal, which `docs/conventions.md` has for it.
- The agent is told the issue itself also when that names a change, as the agent of `record` is, and the commit needn't have the
  change.
- The issue's comments aren't read. What was agreed there has to be in its text first.
- `blocked_by` in GitHub is what the flow `task` waits for, and `## Change` is where it finds the change's name.
- The step uses the tools Bash and Read, as a review does. Unlike a review it may go on with another model after a refusal, so
  it gets no `switchModelsOnFlag`. It hands on no report: `left` has what there is to say.
- A build's reviewers are the steps whose result is `findings`, so a build doesn't run this one.
- The scenarios of `refine-step` run as tests with the sentences there are. The issue in them has to be a Story of loom's for
  this step, and the stand-in agent hands back four empty lists.

GitHub's REST API, as the step needs it. None of these calls was tried for this proposal:

- `GET /repos/{owner}/{repo}/issues/{number}/sub_issues` lists the sub-issues, and `GET .../issues/{number}/timeline` has an
  event `cross-referenced` for each issue or pull request that links the issue, with it in `source.issue`. One with
  `pull_request` is a pull request, and `repository.full_name` says where it is. Both have pages of at most 100.
- REST doesn't say who last edited a text. GraphQL does, as for the step's own issue, and leaves out the `[bot]` at the end of
  an App's login: its `__typename` is `Bot`.
- `POST /repos/{owner}/{repo}/issues` takes `title`, `body` and `type`, the type's name. GitHub drops the type without a word when
  the caller may not set it, so the answer's `type` has to be looked at.
- `POST .../issues/{number}/sub_issues` takes `sub_issue_id`, and `POST .../issues/{number}/dependencies/blocked_by` takes `issue_id`.
  Both want the issue's `id`, not its number.
- An event `cross-referenced` may appear a little after the issue is filed. Runs of the sandbox come one after the other, so
  this matters only to one that starts right after another on the same issue.

By hand, before the step is used:

- The App gets Issues: write on its page, and the organization accepts it (`docs/setup.md`). Until then its sign-in fails.
- In `.github/workflows/finalize.yaml`, when the check's output `result` is `issues`: a sign-in as the App with
  `permission-issues: write` for loom alone, and then `go run ./cmd/finalize file-issues` with `STEP`, `REPOSITORY`, `ISSUE` and
  that token as `GH_TOKEN`. It finds the checked issues in `RUNNER_TEMP`, as `comment-findings` finds the findings. Until this is there, the
  run page shows what was handed back and nothing is filed.
- If the issues get a package of their own in `internal/`, the list of paths in `.github/workflows/sandbox.yaml` names it.
- In `openspec/specs/glossary.md`, the word "patch" stands for the result of every step without findings. It gets the word
  "issues" beside it.

Left to other changes:

- The flow that runs the step is [loom#538](https://github.com/tunnel49/loom/issues/538). Nothing uses the step before.
- Reading the discussion ([loom#478](https://github.com/tunnel49/loom/issues/478)).
- Ideas in weave, and parts that belong in another repository ([loom#471](https://github.com/tunnel49/loom/issues/471)).
