# The factory loop

How a change goes from an issue to a merged pull request in the factory on Temporal
(theme [#204](https://github.com/tunnel49/loom/issues/204)). This page is the current picture. It
replaces the pipeline in [#145](https://github.com/tunnel49/loom/issues/145), which is kept as
history.

**Status:** being built, starting with a proof of concept
([#206](https://github.com/tunnel49/loom/issues/206)). Until it runs, Loom works as
[design.md](design.md) describes. Terms are in [glossary.md](glossary.md).

## The loop

```mermaid
flowchart TD
    issue(["Issue labelled loom:queued"]) --> scen["The change's scenarios, frozen"]
    scen --> tests["Write behaviour tests<br/>(agent that can't see the implementation)"]
    tests --> impl["Implement the change<br/>(agent builds against the tests)"]
    impl --> pr["One pull request"]
    pr --> ci["ci"]
    ci --> review{"Operator approves?"}
    review -- yes --> merged(["Merged, issue closed"])
```

1. **Queue.** An operator labels an issue `loom:queued`. That starts one Workflow Execution on
   Temporal, which keeps track of the change until it is done.
2. **Scenarios.** The change's OpenSpec scenarios are the scope. They are frozen before any test or
   code is written, and no later step can edit them.
3. **Behaviour tests.** An agent writes the behaviour tests from the frozen scenarios. It can read
   the specs and the existing tests, but not the implementation.
4. **Implement, in one step.** The step's scope is the whole change
   ([one Task](conventions.md#issues)). The agent builds against the behaviour
   tests and may add unit tests of its own. It is not told to work test-first. This is a starting
   point to test against other ways of splitting ([ADR 0021](decisions/0021-one-step-per-task/adr.md)).
5. **Pull request.** The run ends in one pull request for the whole change. ci runs on it.
6. **Merge.** Nothing merges without the operator's approval
   ([ADR 0005](decisions/0005-merge-approved-prs/adr.md)), except in the repositories on
   `config/factory-repositories.yaml`, none so far. There the workflow `factory-merge` merges a pull request on
   which every condition holds, or puts it in the merge queue where `main` has one ([ADR 0026](decisions/0026-an-app-merges-in-factory-repos/adr.md)).

**One run is one change:** one Task, one OpenSpec change, one pull request
([conventions.md](conventions.md#issues)).

**One run at a time per repo.** Only one flow works on a repo at any time, except for the flow `discuss`; the next waits. A
flow may run several sandboxes at once, and handles that itself.

## Inside a step

Every agent step runs the same way, as separate GitHub Actions jobs on fresh machines:

| Job | What it does |
|---|---|
| prepare | Packs the commit's files and the step's definition for the next job |
| act | Runs the agent in a sandbox that opens only what the definition names, and hands back a patch |
| verify | Only when a check needs code run: applies the patch, runs the tests and reports facts |
| finalize | Checks the patch and the facts against the definition, then pushes. The workflow reads from GitHub that the run has ended |

### What the agent is told
The step's instructions, for a step that asks for them (`split` and `propose` do) loom's conventions on issues
([sandbox.md](sandbox.md#the-issue-a-step-works-on)), the repository's `FACTORY.md`, and the change to build. The issue names the OpenSpec
change ([ADR 0029](decisions/0029-provisional-the-agent-can-run-its-scenarios/adr.md)):

```markdown
## Change
count-words
```

prepare then takes the proposal, specs and task list of `openspec/changes/count-words/` from the commit the run
works on, and the agent gets them word for word in place of the issue's text. The act job's log shows it all.
The agent also finds the change's specs as files at their paths, to read and run, and not to change, and the change's
task list, to tick what it did. Its workspace holds nothing else under `openspec/changes/`: neither the proposal and
design nor any other change.

- **The change is merged to `main` first,** in a pull request of its own. The run stops before the agent starts
  when the commit lacks it. A person writes it, or the step `propose` does for a Task that names it: its agent is
  told the Task, and its pull request waits for a person's approval and leaves the Task open
  ([sandbox.md](sandbox.md#a-step-that-proposes)).
- **The step `discuss`** answers what people wrote on an issue, of any type: it is told the issue's title and text, never
  a change in their place, and the discussion, with the factory's own earlier answers in it. It changes nothing and hands back an
  answer, which finalize checks and shows on the run page ([sandbox.md](sandbox.md#a-step-that-discusses)). The flow `discuss`
  runs it on loom's own Tasks and writes the answer as a comment (below).
- **A decision record** that a change rests on is written by a person, or by the step `record` for an issue that settles
  the decision: its pull request closes the issue, and merging it, by a person, makes the decision
  ([sandbox.md](sandbox.md#a-step-that-records)).
- **The agent does the whole task list in one run.** How to write one for it: `openspec/config.yaml`, the rules
  for tasks. It turns `[ ]` into `[x]` for each task it did, and finalize fails the step when its patch does
  anything else to a `tasks.md`. A task that stays unticked wasn't done, or the agent couldn't tell; nothing in the
  factory ticks it later, so the person who archives the change looks at it.
- **The factory's pull request archives the change it builds,** when every task is ticked and
  it fits its specs: finalize merges it into them and moves it to the archive itself, with no package fetched. It refuses
  a requirement that the spec lacks or has already, and a modified one that leaves out a scenario. Otherwise the change stays where it is, the pull request is opened all the same and says under
  "Not archived" why, and a person archives the change in a `docs` pull request after it has merged. The step `propose`
  archives nothing.
- **An issue without `## Change`** is given to the agent as it is, title and text.

### A pull request that is wrong

When something is wrong with a pull request the factory opened, the step `fix` goes on with it instead of a person
starting over. It works on the pull request's newest commit, and its agent is told, after what `implement` is told, what
people with Write in loom have written on the pull request since that commit. Its patch is one more commit on the same
pull request, with the agent's report as a comment; no new pull request is opened. A person still merges it
([sandbox.md](sandbox.md#a-step-that-fixes)).

### What comes out
The agent has no GitHub access and no credential. A patch that breaks a rule is rejected whole.
[sandbox.md](sandbox.md) has the design.

## The proof of concept

The first version is the smallest loop that runs: one implement step for one scenario, on
`loom-e2e`. It is built in this order:

1. **One step, without Temporal.** A plain GitHub Actions run takes a queued issue holding one
   scenario through prepare, act and finalize, which opens the pull request. The agent writes its
   own tests, and there is no verify job.
2. **Temporal in front of that same step.** A build, one Workflow Execution, runs the implement step on
   one issue: it starts the step's run, follows it through GitHub and stops it when it takes too long
   (`build/`, spec [change-build](../openspec/specs/change-build/spec.md)). Anyone with Write in loom starts it
   with the form of `build.yaml`, whose one job also runs the Worker until the build has ended and then shows
   what Temporal billed. Nothing else is added, and it comes before any second step.

3. **Every reviewer after it.** In loom, loom-e2e and dialekt, the build then runs every step whose definition in
   `config/sandbox/` on loom's `main` has `result: findings` ([sandbox.md](sandbox.md#a-step-that-reviews)), all at
   once, each on the commit that finalize pushed and for up to 30 minutes, and ends when the last has ended. A new
   reviewer is a new file there and nothing else. There are three: `review`, `review-general`
   (any problem that matters, with facts about the live setup) and `review-with-history` (the question of `review`, and the
   Task's discussion too; [sandbox.md](sandbox.md#a-step-that-reviews)). The build reads the list once, so that a build that goes on after a lost job runs the same ones. The
   build's page links the pull request and has a line for each reviewer, with its run and its `block` and `soon`
   findings, in the order of the reviewers' names. While they run, Temporal's page names each one that isn't done. A review that fails or takes too long gets a warning that names it, and the others run all the same.
   The reviews stop nothing, and don't wait for the pull request's ci. Other repos' changes aren't reviewed yet, since
   the findings are public.

**When Claude's limit is used up.** The agents share one Claude subscription. When its limit stops an agent, the act job's
error says "Claude's limit is used up until 2026-12-24T07:00:00Z." (without the time when Claude Code gave none). A build
that reads this in the error of `implement` or of a review, with a reset at most 5 hours away, waits until a minute after
it (Temporal's page says for what and until when) and runs that step again, from the beginning and on the same inputs:
`implement` on the newest commit of `main`, a review on the same commit. It does so once for each step; a second stop, a reset
further off or none given make the step fail as any failure does. A review that waits for it holds up no other: the rest go on meanwhile. The flow `review` waits likewise; `propose` and `fix` don't.
While a build waits, the next one for the repository waits too. A flow may last 48 hours in Temporal, but its job ends after 6:
a build that still waits then stays open, and the next job goes on with it (spec
[change-build](../openspec/specs/change-build/spec.md)).

Every step runs in a flow like this one. The form takes the flow's name, `build` unless it says otherwise, and a new flow
is Go code in `build/` alone.

**The flow `review`** has a commit that already exists reviewed, for the issue it is told, by the same reviewers that a
build runs, all at once. It writes no code and opens no pull request, and what the review finds doesn't make it fail: its page has
a line for each reviewer's run with its `block` and `soon` findings. It fails when it is given no commit, for a repository whose
changes aren't reviewed (only loom, loom-e2e and dialekt are reviewed), or when a review fails, takes over 30 minutes or can't be
read, after it has run the other reviewers. The review
sees what the commit changed from its parent. To start it, give the form the flow `review`, the repository, the issue and the
commit in the field `commit`, which `build.yaml` passes to the job as `COMMIT` (spec
[commit-review](../openspec/specs/commit-review/spec.md)). The same commit can be reviewed again.

**The flow `propose`** writes a Task's change: it runs the step `propose` ([sandbox.md](sandbox.md#a-step-that-proposes))
once, on the repository and issue it is told, and ends with links to the pull request that the step opened and to the step's
run. The step's agent is told the Task's discussion too and follows what people settled there: what a person wrote last
counts over the Task's text, and what the factory wrote is a suggestion until a person agrees. It runs no other step and
waits for no person. It keeps a build's rules for its step: it starts it at most once, stops its run after 2 hours or when
the flow is cancelled, and goes on where it was when the job is lost. When the step doesn't succeed, which is how the
agent's writing nothing shows (it does so when the Task takes more than one change, or rests on a choice that nobody has
made, or a question in the Task's discussion that the work can't go on without is still open), the flow fails and says that
no change was written, and for an issue in loom it also says why on the issue (below). The run page says only that the run
failed, and where the agent's reason is: at the end of the log of the run's job `act`, which the flow links. When the pull request can't be read, the flow still succeeds, with the run's link and a
warning. The flow doesn't check whether the change is already on `main` or in an open pull request: a step can't push to a
branch that exists, so a second run opens nothing. To start it, give the form the flow `propose`, the repository and the
issue (spec [change-writing](../openspec/specs/change-writing/spec.md)).

**What the issue gets when there is no design.** For one of loom's issues, a flow `propose` that ends without a design (also
inside the flow `task`) comments there, so that nobody has to look in a log. The comment begins with
`<!-- loom:no-design try: <the ID of the flow's run in Temporal>`, mentions whoever asked, and gives the agent's reason in its
own words and a link to the step's run. The step `propose` hands the reason out of the sandbox: when its patch changes nothing
and its agent left a report, the finalize job puts it in `no-change.json` for the artifact `no-change`, which isn't encrypted
since the flow's job has no key and the text is meant for a public comment. When there is no reason (the step failed, was
stopped, or its patch was rejected) the comment says that the step failed and that there is none, and links the step's run, or
the run of the flow's own job when the step couldn't be started. The agent's text is made harmless as in an answer: it notifies
nobody, links and closes nothing, and shows no image or markup. Cancelling the flow writes no comment. When GitHub refuses the
comment, the run page says what it says without the comment, and also GitHub's message. For an issue in another repository there
is no comment: the job's token writes to loom's issues only.

- **Who is mentioned** is `GITHUB_TRIGGERING_ACTOR`, the person who started the run of the flow's job or ran it again. When that
  is an App (a name that ends in `[bot]`), it is the person in `ASKED_BY`, which `build.yaml` has from the input `asked-by` of the
  workflow that started it (`start-task.yaml` sets it to who labelled, commented or merged; the flow `discuss` sets it to who wrote the answer).
  When neither is a person, nobody is mentioned and the comment begins with "The factory". Who asked goes into the flow when it
  starts and stays with it: a job that finishes a flow which another job left mentions the one who asked for that flow. It doesn't
  make a flow another one.
- **One comment for one try:** the first line names the flow's run, so a flow that writes it again (GitHub's reply was lost, or
  another job goes on) finds the comment and writes no second one. A flow started again for the issue is another try and
  writes another comment. The mark counts only in a comment that `github-actions[bot]` was the last to write, like an answer's.
- **The discussion below it.** A step that is given the issue's discussion is told this comment as the factory's, in other words
  than an answer ("The factory wrote no design for this Task, and said why"); it is no answer and starts no round of `discuss`.
- **An answer below it starts the design again.** When the newest comment of the factory's that is an answer or a reason for no
  design is such a reason, a design is what the Task is due, and someone with Write comments below it, the flow `discuss` sets 👀 on
  that comment and starts `build.yaml` with the flow `task`, the repository, the issue and `asked-by` set to the one who wrote
  it, once and without trying again. It writes no comment and runs no step, and succeeds with a link to where the flow was
  started; when GitHub refuses to start it, the issue gets the comment that the factory couldn't answer, and the flow fails with
  GitHub's message. Nobody has to copy the answer into the Task or set the label again. When a design is there by now (the change is
  on `main`, or a pull request of the factory is open), a round runs as for any other comment. The flow `task` waits for the
  repository's lock, so `discuss` doesn't wait for it to end. Two answers in a row can start the flow twice: the second finds the
  open pull request and starts nothing.

Specs [change-writing](../openspec/specs/change-writing/spec.md) and [issue-discussion](../openspec/specs/issue-discussion/spec.md).

The flow also has the design recorded. When the change has a `design.md`, the job finalize of the step asks
`tunnel49/starling` to record it, with the pull request's title among what it hands over (`go run ./cmd/finalize request-recording`, after `open-pull-request`) and leaves what came
of the request in `recording.json` in the artifact `pull-request`; no file means that nothing was asked for. The flow then waits
up to 30 minutes, with one Activity that looks again by itself, for the run of `tunnel49/starling` titled
`<repository>#<issue>` that was created after the step's run, and links the page
`https://tunnel49.github.io/starling/<repository>-<issue>.html` on its run page. When there is no page in the end (the request
was refused, the run failed, none showed up or it hadn't ended), the flow still succeeds, with a warning that says why. The
job finalize signs in for `starling` and runs the command in two steps of `.github/workflows/finalize.yaml`.

The link to the page is also where people look. The description of the pull request of a proposal whose change has a
`design.md` begins with the line "Listen to the design: <address> (the page comes a few minutes after this
pull request).", above `## What` (`internal/finalize`; spec [step-result](../openspec/specs/step-result/spec.md)). For a Task in loom, once the
design is recorded the flow adds one comment with the address and the pull request to the Task's issue, unless its own comment
(marked by an HTML comment) is there; the issue's text isn't changed. A Task in another repository gets no comment, since the
flow's token writes issues in loom only, and a refused comment is a warning on the flow's run page.

**The flow `record`** has a decision that an issue has settled recorded: it runs the step `record` once, on the repository and
issue it is told, and ends with links to the pull request that the step opened and to the step's run. It runs no other step
and waits for no person; a person merges the pull request, which makes the decision. It keeps a build's rules for its step: it
starts it at most once, stops its run after 2 hours or when the flow is cancelled, and goes on where it was when the job is
lost. When the step doesn't succeed, which is how the agent's writing nothing shows (it does so when the issue doesn't settle
the choice, or settles more than one), the flow fails and says that no record was written; the agent's reason is at the end of
the log of the run's job `act`, which the flow links. When the pull request can't be read, the flow still succeeds, with the
run's link and a warning. The flow doesn't check whether the decision has a record or an open pull request with one. A
second run opens nothing while the first one's branch is there, but it opens another pull request once that branch is gone or
the issue has a new title. To start it, give the form the flow `record`, the
repository and the issue (spec [decision-recording](../openspec/specs/decision-recording/spec.md)).

**The flow `fix`** has a pull request of the factory's fixed: it runs the step `fix` once, on the repository and issue it is
told and on the newest commit of the open pull request to `main` that the factory opened for that issue (by
`tunnel49-loom-finalize[bot]`, from a branch `implement/<issue>-…` of the repository itself), and ends with links to the pull
request and to the step's run. In loom, loom-e2e and dialekt it then has the commit the step pushed reviewed, as a build has
its commit reviewed: by the same reviewers, all at once, with the same limit and the same lines on the run page; a fix
in another repository isn't reviewed. A review that finds something, fails or takes too long doesn't make the flow fail, and
starts no other fix; when the pushed commit can't be read from the step's run, the flow warns and starts no review. It runs
no other step but the reviewers. It fails, and says why, when the issue has no such open pull request,
when it has two (one has to be closed first; the message links both), when GitHub refuses to list the pull requests, and when
the step doesn't succeed: when nothing on the pull request says what to fix, its job `prepare` fails and the flow gives that
job's message. In every case but the last no run is started. It keeps a build's rules for its step: it stops its run after
2 hours or when the flow is cancelled, and goes on where it was when the job is lost. It doesn't wait for ci. The flow takes longer by the reviews, and the repository's next flow waits for them. To start it, give the form the flow `fix`, the repository and the issue (spec
[pull-request-fix](../openspec/specs/pull-request-fix/spec.md)).

**The flow `task`** works on a Task that has the label `loom:active`, and finds out which phase is due. The label says that
the factory works on the issue, and nothing about where it stands: the flow never sets it or takes it off. When the change
the Task names (under `## Change`) is on `main` and no open issue blocks the Task, it builds, as the flow `build` does. When
the change is neither on `main` nor in the archive (`openspec/changes/archive/<date>-<name>/`), it runs the step `propose`, as
the flow `propose` does, also when the Task is blocked; both end with the same links. It starts no step, and succeeds with the
reason and a link to what the Task waits for, when the issue is closed, lacks the label or isn't a Task, when a pull request
of the factory for the Task (a branch `propose/<issue>-…` or `implement/<issue>-…`, opened by `tunnel49-loom-finalize[bot]`)
is open, when open issues block it, or when its change is archived. It fails, and starts nothing, when the Task names no
change or when GitHub doesn't say what the flow has to know. A phase runs within the flow, since the
lock keeps a repository to one flow at a time. For loom's own Tasks it starts by itself (`start-task.yaml`): when someone with
Write in loom sets the label, and when the pull request in which the factory wrote the Task's change is merged. After
anything else, such as a merged change that a person wrote or a blocking issue that was closed, and for another
repository's Task, give the form the flow `task`, the repository and the issue (spec
[active-tasks](../openspec/specs/active-tasks/spec.md)).

**Which Tasks start.** For a Task in loom, the flows `task`, `propose` and `build` start a step only when the flow `split` filed the
Task (GitHub names `github-actions[bot]` as its author, `user.login`), when its author is on the list `authors` in
[`config/task-authors.yaml`](../config/task-authors.yaml) (empty; logins compared without regard to case), or when it was filed
before `since` in that file (2026-12-29T00:00:00Z). Who edited it later or started the flow doesn't matter. Otherwise they start nothing and
fail, name the author and say that the work needs a Story. The file is read from the commit of loom that the flow runs from; a file
that is missing or wrong fails the flow before any step. A Task in another repository isn't checked. For other work: say in a Story who it
helps and start the flow `split` for it.

**The flow `discuss`** runs one round of the discussion on one of loom's own Tasks, and answers what people wrote there. It
reads the issue: it is open, has the label `loom:active` and is a Task (otherwise it starts no step, writes nothing, and
succeeds with the reason), and someone with Write in loom was the last to write a comment that no answer covers. An answer is
a comment that `github-actions[bot]` was the last to write and that begins with `<!-- loom:answer read-to: <address of a
comment> -->`; the newest one covers the comments up to the one it names, so the issue itself says where the discussion stands,
and nothing else keeps track. When all are covered the flow starts no step and says so. Otherwise it sets 👀 on the newest
comment that makes the round due, runs the step `discuss`, and writes what the step hands back (the artifact `answer`) as one
comment: what was asked with the reply, what the agent understood, what it needs to know (numbered, each with its suggestion)
and what is still open, a part that is empty left out. The agent's text is shown as text: nothing in it mentions, links, closes,
embeds or marks up anything. When the step has nothing to say, no comment is written and the flow succeeds with a link to the
step's run; the person's comments then still count as not answered. When a round fails or is cancelled, the issue gets one
comment that says that the factory couldn't answer and links the run of the flow's job, never the reason, and another comment
starts a new try. It fails for an issue outside loom. It runs beside the other flows: it holds no lock, waits only for another
round of the same issue (each issue has a Task Queue of its own), and no other flow waits for it, so its entry in Temporal's
list, `discuss loom#479`, has no lock beside it. It keeps a build's rules for its step but doesn't wait for Claude's limit. The
sandbox runs steps side by side, so a round waits there for no other step. A new comment by someone with Write starts it
(`start-task.yaml`), but not one by `t49-wren`, the account that Claude's sessions write with, nor a change to an older comment.
After those, or after a round that failed, write another comment, or give the form the flow `discuss`, the repository `loom`
and the issue (spec
[issue-discussion](../openspec/specs/issue-discussion/spec.md)).

<a id="the-flow-split"></a>**The flow `split`** makes the Tasks of one of loom's own Stories. It reads the issue: it is open, has the label
`loom:active` and is a Story (otherwise it starts no step, writes nothing, and succeeds with the reason). It runs the step
`split` ([sandbox.md](sandbox.md#a-step-that-splits-a-story)) once and files each Task that the step hands back (the artifact
`tasks`), in the order of its list: an issue in loom of the type Task, with no label, so that nothing starts on it by itself; then
it makes the issue a sub-issue of the Story, and sets what blocks it (the Tasks before it in the list, and the sub-issues of
the Story that name a change it comes after). A Task's text begins with what it gives the Story, then says what it assumes (no heading when it assumes nothing), and names its change under
`## Change`. What a Task assumes is what to check and correct before the Task is worked on: a filed Task starts nothing by itself. Then it writes one comment on the Story: it begins with the Story's cases (what this Story would have changed), then a link to the step's run, a link to each Task, and the questions that a
person has to answer, numbered, each with its suggestion; the step asks only what a person has to answer. The agent's words are shown as text, as in the answers of `discuss`. The Story's title, text
and labels are never changed. When the step turns the Story down (no case is left that would have gone differently, isn't put right already and whose cost the text tells, or it is a Proposal that holds more than one Story), the flow files no Task and writes one comment, which says that the factory turned the Story down and why, links the step's run and asks nothing; the flow succeeds and says so. The Story stays open and as it is: what happens to it is up to a person. When the step hands back no Task and nothing unclear, and doesn't turn the Story down, no comment is written, and the flow
succeeds and says that there was nothing to file. It holds the repository's lock, like every flow but `discuss`, keeps a build's rules
for its step, and doesn't wait for Claude's limit.

- **A Task that comes after a change that nobody knows** (neither the step's list nor a sub-issue of the Story names it): the flow
  files nothing, writes no comment and fails, naming the Task and the change.
- **When GitHub refuses** a Task or one of its links, the flow tries none of them again, files no further Task, writes no
  comment and fails with GitHub's message and links to the Tasks it had filed. When GitHub refuses the comment on a Story that is turned
  down, the flow fails with GitHub's message, which doesn't say that Tasks were filed.
- **What to do after a start that broke off:** look at the Tasks that the failure names, and at the Story's sub-issues, and
  finish or close what is half done: a Task without its link as a sub-issue, or without what blocks it. Then start the flow again.
  The step is told every sub-issue that is there, open and closed, so it hands back only what is missing. A Task that was
  filed but isn't a sub-issue is not told to it, so link it first or close it.
- **Before a filed Task is worked on,** nothing is needed: the steps work on a Task that the factory filed in loom, as
  `github-actions[bot]`, and that nobody has changed or renamed since. Once someone without Write in loom, or a job, changes
  it, the steps refuse it until someone with Write has written it.
- **To start it,** give the form of `build.yaml` the flow `split`, the repository `loom` and the Story's number. The label does
  not start it yet: that is a change of `start-task.yaml` that is still to be made by hand.

Spec [story-split](../openspec/specs/story-split/spec.md).

To follow a build, open it in Temporal's UI under its repository and issue, such as `loom-e2e#41`; another flow has its
name before that, such as `review loom-e2e#41`. Beside each in the list, except for `discuss`, is a second entry, the lock, of
the type "Lock the repository" and named after the repository alone, such as `loom-e2e`. A flow holds it from before its first
run of a step until its runs have ended, and Temporal allows only one open workflow of a name: so the lock keeps a repository to
one flow at a time, `discuss` apart, however the flow was started. A flow that is refused the lock ends at once, and its job finishes what is open
in the repository and then starts it again. The build's timeline has a bar for each thing it does (the one that lasts as long as a review has the reviewer's name), named in
plain words ("Start the GitHub run", "Implement", "Find the pull request", "Find the reviewers", "Review", "Count the review's findings"), and
while it runs, its current details say where it is, with links. The bar that starts a step's run links what the run works
on (the issue, or the pull request for the review). The bar that lasts as long as the run has the step's name and links
the run, also while it runs, and is a single try: only something that went wrong shows as a retry. When the step fails, that
bar is red and holds how the run ended, the job that failed and the job's own message (the one GitHub shows as the job's
error, not "Process completed with exit code 1."), with a link to the run. A run that was cancelled in GitHub has no job
to name, and one whose reason GitHub doesn't give says so with GitHub's answer. The build's own result says the same. The
build's token reads the jobs and their annotations with the permission `checks: read`.

The behaviour test step, and Tasks with several scenarios, come after that.

### Runs in Grafana

Each time a step of a flow has ended, the flow sends it to Grafana Cloud as a span (spec
[runs-in-grafana](../openspec/specs/runs-in-grafana/spec.md)): the step's name, its start and end, whether it failed
and why, and a link to its run. A review's span has its numbers of findings. The opening of a pull request is a span with
its link, and when the flow ends it sends a span of itself, `build loom-e2e#41` or `review loom-e2e#41`, above the others.
Every span names the change, and all of an issue's, also of several flows, are one trace. The IDs are computed, not random
(the trace's from the repository and issue, a step's from its GitHub run, a flow's from its run in Temporal), so a request
that is sent twice adds nothing. A span's `service.name` is `flow`, `step` or `pull request`.

The Activity "Send it to Grafana" sends what is new since the last one: one for each step, and one for the end. The job takes
three settings from its environment, which `build.yaml` sets: `GRAFANA_OTLP_URL`, such as
`https://otlp-gateway-prod-eu-west-2.grafana.net/otlp`, `GRAFANA_OTLP_USER`, a number, and `GRAFANA_KEY`. Without all
three nothing is sent, and the run page has a warning that names the missing one, unless none is set. When Grafana
refuses a request or can't be reached for a minute, the flow goes on and ends as it would have, nothing more is sent, and
the run page has one warning with Grafana's answer. The key is in neither the log nor what Temporal keeps.

**Themes.** The graph "What the factory worked on" has a row for each open Theme, so the same request also holds spans of
`service.name` `theme`, in a trace of their own for each flow, so that the change's trace shows each step once. Their attributes
are `theme` (the Theme's title without `Theme: `), `change`, `link` and `at` (the step's start in milliseconds since 1970). The
flow sends one for each step and each open Theme that lists the step's issue or an issue above it, with the step's name, start,
end and failure; one without `theme` when no Theme does. When it ends, it sends a span `idle` without length, with `at` 0 and
no link, for every open Theme and one without `theme`, so that a Theme without work is known too.

The open Themes are the open issues of the type Theme in `tunnel49/loom` and `tunnel49/weave`
(`GET /repos/{owner}/{repo}/issues?type=Theme&state=open`). A Theme lists an issue when a list item under its heading
`## Issues` (up to the next heading of that level, smaller headings included) begins with the issue's link. Only a list item's
first link counts, and a mention elsewhere doesn't. The issue above one is `GET /repos/{owner}/{repo}/issues/{number}/parent`,
which answers 404 when there is none; it may be in another repository and have one above it in turn. The Activity reads all of this with the job's
token, so Temporal bills nothing more. Without Grafana's settings, GitHub isn't asked. When GitHub refuses, or takes longer
than half a minute, the flow sends everything else, no span for a Theme, and the run page has one warning that says why.

**Principles.** The graph also needs the principle each step worked for, and all nine in their order, so the same request holds
spans of `service.name` `pillar` (the field in GitHub and the scores in Grafana call a principle a pillar), in a trace of their
own for each flow. With each step's span the flow sends one with the step's name, start, end, failure, reason and link, and the
attributes `pillar` (the principle) and `position` (1 to 9), `change` and `title`. When no principle is found, the span has
neither `pillar` nor `position`. When the flow ends, however it ends, it sends a span `idle` without length, at the flow's end and
without link, for each of the nine, with `pillar` and `position`, so that a principle without work has a row too. A metrics query
over these spans sorts its rows by the attributes it groups by: grouped by `position` and then `pillar`, the principles come in
their order, and those without work have the spans without length. (A search for traces comes back empty in our Grafana Cloud,
metrics queries work.) The names are those of `pillar_score`: the field's eighth value, `Humans spend their time on problems, not
reviewing`, is sent as `Humans spend their time on problems, not on reviewing`. A value that is none of the nine is sent as it
stands, without `position`, and has no span without length.

The principle is the field Pillar of the flow's issue or, when it is empty there, of the nearest issue above that has it, up to 20
levels (`GET /repos/{owner}/{repo}/issues/{number}/issue-field-values`; the issue above is found as for the Themes). It is read
with the job's token, so Temporal bills nothing more, and it is kept for the rest of the job. Without Grafana's settings, GitHub
isn't asked. When GitHub refuses, or takes longer than a quarter of the Activity's time left, no step gets a span for a principle
or for none, the spans without length and everything else are sent, the next step asks again, and the run page has one warning
about the principles with the status and the text. The principles and the Themes don't depend on each other.

**Title.** Every span that names a change also has the attribute `title`, the title of the change's issue, so that Grafana
can show what the work was and not only its number; the spans for Themes have it too, those without length included. The
first request of a flow asks GitHub (`GET /repos/{owner}/{repo}/issues/{number}`), with the job's token, so Temporal bills
nothing more. The flow keeps what it gave for all its spans, also when another job goes on with it. When the issue is renamed
while the flow runs, the flow keeps the title it had at its first request, and the new one shows from the next flow on. When
GitHub doesn't give the title, the spans have none, the flow ends as it would have, and the run page has one warning with
GitHub's status and text. Without Grafana's settings, GitHub isn't asked.

### The sessions on the issue

The session of a run, which is every command of the agent, what came back and each change, is saved on the issue that the step
worked on (spec [agent-sessions](../openspec/specs/agent-sessions/spec.md)). A review's goes on the Task whose change it
reviewed. When a run of a step has ended, however it ended, the flow that started it reads the session from the log of the
run's job `act` and saves it as an issue artifact of the type `generic`, in the repository the issue is in. The artifact is
named `implement run 52083190570`: the step's name and the ID of its run in GitHub. The lines of the session are those of the
log that begin with `{"type":`, or with `{` and have `"type":"result"` in them, in the log's order, without their times, with a
line break between them. They are never parsed, so a line that GitHub masked is saved as the log has it.

A session of more than 1,000,000 bytes is saved in parts of at most that many bytes, never cut inside a character, named
`implement run 52083190570 part 1 of 2` and `part 2 of 2`. Put the texts of the parts together in the order of their numbers
and you have the session, byte for byte. The same log always gives the same parts.

The Activity "Save the session" reads and saves, in the job's own process, so the session is never in what Temporal keeps. It
waits at most 10 minutes for each run, tries again when GitHub throttles it (not before the delay GitHub gives), fails or
doesn't answer within a minute, and lists the issue's artifacts before a new try so that none is on the issue twice. The step's span in
Grafana ends when the run ended, not when the session was saved.

A run that ended before its agent started has no session: nothing is saved and nothing is warned about. When a session can't
be saved, the run page of the flow has one warning that names the step and the issue, links the step's run and has GitHub's
own message, and the flow ends as it would have. That also holds for an issue in a repository that the job's token can't
write to, and for a run that couldn't be stopped, whose session isn't saved since it hasn't ended.

An issue in loom is saved with the job's own token (`GH_TOKEN`). For an issue in another repository the job has no right to
write to, so, when it has a `SESSIONS_CLIENT_ID` (setting, see [setup](setup.md#an-app-that-trusts-a-workflow)), the Activity
signs in as the App `tunnel49-loom-sessions` after it has read the session: the job's identity token, the App's installation
in that repository, and a token for that repository with `issues: write` alone. It makes a new one each time, since the token
lasts an hour and a build takes longer, and it doesn't sign in when the log has no session. Only the calls for the issue's
artifacts use that token; reading the run and its log use `GH_TOKEN`. The sign-in is tried again as saving is, within the same 10
minutes, beginning each time with a new identity token. A 401 to the App's token in the first 5 seconds after it was made is tried again, since GitHub may not know it yet. When GitHub refuses it, or still fails after the 10 minutes, the session
isn't saved and the warning says that the sign-in failed, with GitHub's message. Without a `SESSIONS_CLIENT_ID`, GitHub is asked
with `GH_TOKEN` and refuses an issue elsewhere, which is the warning above. No token is printed or kept by Temporal (spec
[agent-sessions](../openspec/specs/agent-sessions/spec.md)).

## Decisions behind it

| Decision | Where |
|---|---|
| Temporal Cloud, with the workflow in Go, and where its Worker runs | [ADR 0022](decisions/0022-temporal-runs-the-factory/adr.md) |
| Agents run on our own prompt, in Claude Code | [ADR 0016](decisions/0016-own-prompt-in-claude-code/adr.md) |
| Agent instructions start from a specification and principles | [ADR 0017](decisions/0017-instructions-from-a-specification/adr.md) |
| Prompts and ways to split the work are compared on real work, and no person picks | [ADR 0018](decisions/0018-compare-on-real-work/adr.md) |
| Established practices rather than a vendor, and code is cheap to rewrite | [ADR 0020](decisions/0020-established-practices-not-vendors/adr.md) |
| One run is one change, built in one implement step: a starting point to test | [ADR 0021](decisions/0021-one-step-per-task/adr.md) |
| A separate agent writes the behaviour tests, and agents aren't told to work test-first | [ADR 0021](decisions/0021-one-step-per-task/adr.md) |
| Every step runs in a Temporal flow | [ADR 0030](decisions/0030-every-step-runs-in-a-flow/adr.md) |
| The issue names the OpenSpec change, and the agent is told that change | [ADR 0029](decisions/0029-provisional-the-agent-can-run-its-scenarios/adr.md) |
| One run at a time per repo: running several adds more pain than value for now | [ADR 0021](decisions/0021-one-step-per-task/adr.md) |

## Not decided yet

- **Does the run wait for a person to approve the scenarios?**
  [#315](https://github.com/tunnel49/loom/issues/315) proposes that it does;
  [#204](https://github.com/tunnel49/loom/issues/204) (D2) recommends that it doesn't, with the
  specs reviewed on the change's pull request.
- **Where the scenarios come from:** a step of the run, or a spec pull request before it
  ([#315](https://github.com/tunnel49/loom/issues/315)).
- **How the behaviour test step and the implement step build one pull request:** in the sandbox
  design each step pushes its own branch, which fits the proof of concept's single step.
- **What happens when a step fails:** how often it is retried, and when the issue becomes
  `loom:stuck`.
- **How big a Task should be,** now that it alone bounds the implement step. To be learned from the runs
  ([ADR 0021](decisions/0021-one-step-per-task/adr.md)).
- **Which steps follow the implement step.** The first is the review, and more reviewers need no code. Others, such as a refactor, are open.
