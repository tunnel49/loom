# Sandbox isolation for agent steps

Design for running one agent step in isolation ([#206](https://github.com/tunnel49/loom/issues/206),
theme [#204](https://github.com/tunnel49/loom/issues/204)). Terms as in [glossary.md](glossary.md).

**Not built, or not used:** the scratch volume, proxies chosen by name and `run-tests` ([#701](https://github.com/tunnel49/loom/issues/701) takes them out), the
verify job and its collectors, the hook that refuses edits, the managed settings, limits on memory, processors
and processes, and steps that read something private. The text below still describes them.

Status: an agent runs in it, its patch is checked, and
for an issue it becomes a pull request: `.github/workflows/sandbox.yaml` runs the prepare job, which uploads the encrypted
workspace, then the act job, which sets up gVisor on its machine, builds the agent's view of that workspace,
runs Claude Code on the step's instructions in the agent's container, makes the patch of its changes
in another one and uploads it encrypted, and last the finalize job, which checks that patch and lists
the files it changes on the run page. A step is started only by a flow in
Temporal ([factory-loop.md](factory-loop.md)), for any public repo of the organization and
[an issue there](#the-issue-a-step-works-on). Google Cloud refuses a run that a person or a session starts, or a flow's
run that is run again
([tackler#388](https://github.com/tunnel49/tackler/issues/388)). When their code changes the jobs run for
`trial`, a step that opens a few files and asks for a small change. The first real step is `implement`,
whose agent builds the change an issue names, in a Go repository: it can change `cmd/`, `internal/`,
`tests/`, `tofu/`, `config/`, `images/`, `apps/`, the Go files directly in `build/` and anything under
`build/cmd/` and `build/testdata/`, `README.md` and the pages directly in `docs/`, and read
`FACTORY.md`, the Go module files, the modules they name, `openspec/specs/`, `.github/` and `scripts/`, and the specs of
the change its issue names (`openspec/changes/<change>/specs/*/spec.md`), which prepare adds to the definition it
hands on. It can also change that change's task list (`tasks.md`), to tick what it did: finalize fails the step when
the patch does anything to a `tasks.md` but turn `[ ]` into `[x]` ([the check](#checks-what-the-result-must-show)). A task
that stays unticked wasn't done, or the agent couldn't tell, and nothing in the factory ticks it later. The step
`review` can write anywhere in its copy, which is thrown away, and [hands back findings](#a-step-that-reviews). The step `discuss` changes nothing either and
[hands back an answer](#a-step-that-discusses). The step `split` changes nothing and
[hands back Tasks](#a-step-that-splits-a-story). The step
`propose` [writes the OpenSpec change](#a-step-that-proposes) that an issue names.
`record` [writes the decision record](#a-step-that-records) that an issue settles.

The design follows Anthropic's guidance for running Claude Code unattended:
[Choose a sandbox environment](https://code.claude.com/docs/en/sandbox-environments) (a custom
container) and [Securely deploying AI agents](https://code.claude.com/docs/en/agent-sdk/secure-deployment)
(hardened container, gVisor, the proxy pattern, the Unix socket architecture). Where it differs,
[a later section](#where-we-follow-anthropics-guidance-and-where-we-differ) says how and why.

## Goal

An agent step can read only what its sandbox definition hands it, write only the paths it may
write, and talk to nothing but the proxies it is given. It cannot reach GitHub, the runner, the
internet or a credential. Within the trust assumptions below, every way in and out of the
**security boundary** is one we built and check, so the isolation is complete rather than best
effort.

## Complete isolation by default, named openings per Activity

Complete isolation is the baseline every Activity starts from: an empty network (no proxy at all),
a workspace the agent can read nothing in, no credential, the default limits. A non-agent
Activity (a verify check, a test run) stays exactly that. An agent Activity's baseline adds one
thing, the `model` proxy, because Claude Code must reach the model; with
`CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1` the model calls are its only traffic. Each Activity's
sandbox definition then adds only the openings it needs, each one named:

| Opening | Example |
|---|---|
| A proxy, by name, with its own allow-list | a package mirror; a read-only GitHub API for one repository |
| Permissions: readable and writable files (see [Files](#files-permissions-and-policy)) | `openspec/**` readable, `tests/behaviour/**` writable for a test-writing step |
| Policy: the changes allowed (same section) | `tests/behaviour/**` for that same step |
| A scratch volume, by size (see [Files](#files-permissions-and-policy)) | `scratch: 4G` for a step that builds or downloads more than `/tmp` holds |
| The agent's effort, by level: `low`, `medium`, `high`, `xhigh` or `max`; any other is refused, and none leaves it to Claude Code | `effort: high` for the review step |
| Limits | a longer timeout or more memory for a heavy build |
| Checks: what the result must show (see [Checks](#checks-what-the-result-must-show)) | the old tests' killed mutants are still killed, for a test refactor |

There is no general loosening: no "network on", no extra capabilities, no
credential inside the container. Only a definition whose result is findings may make every path writable
(`writable: ["/"]`, as the reviewers do); one with another result is refused, and so is a `policy.allow` that allows every path. An Activity that needs something new gets a new named proxy,
reviewed like any other trusted code. Finalize checks the returned workspace against the same
definition, so what a step may write is stated once.

**Where definitions come from.** Everything trusted that shapes a step (its definition, the
proxies, the hooks and managed settings, `run-tests`, the templates, the
starting context, the setup and finalize code, the image digests) is read only from loom's
`main` (the trusted workflow's own ref), never from the commit being worked on, so no step can
change what the next step may do. A step's definition is `config/sandbox/<step>.yaml` in loom;
prepare reads it from its checkout of loom's `main` and hands that copy on.

**No protected names.** A pattern opens exactly what it matches, as `.gitignore` would: `*.md`
opens a nested `CLAUDE.md` like any other Markdown file. There is no list of names that steer
tools, editors or reviewers; such lists grow without end and still miss one. What keeps those
files safe is a narrow allow-list per step (a step that writes tests allows test files, not
`.github/` or `go.mod`), the sandbox, and review of the PR. The one exception is `.git`: a path
with a component named `.git`, in any case, or a name git's `core.protectHFS` or
`core.protectNTFS` would refuse, is never opened, even when named, because git itself would act
on it.

Patterns in a definition are relative to the repository root (a leading `/` anchors, as in
`.gitignore`): no `..`, no empty segment. A definition that breaks this is rejected
before any job runs, and each rejected form has a unit test.

**`!` follows `.gitignore` exactly,** including its one trap: an exception can't re-include a file
under a folder that is already matched. `/internal/` or `/internal/**` with `!*_test.go` still
matches the tests (both match `internal/run/` as a folder); `/internal/**/*.go` with `!*_test.go`
works, because it matches files, not folders. So where a definition needs an exception, its
pattern matches files.

## The issue a step works on

A step is started for a repo and, if it needs one, an issue there. prepare reads the issue's title and
text and hands them on beside the definition, and the agent is told them after the step's
instructions. An issue's comments are left out, unless the step's definition says `discussion: true`: the agent is
then also told what people with Write in loom wrote on the issue, oldest first and each with its writer, its address and when it was last written,
after the change or the issue (all comments, 100 at a time; a comment that someone without Write in loom, or an App, was the
last to write is left out, and the prepare job's log names whose it was, not what it said). The one exception is an answer
of the factory: on loom's own issues, a comment that `github-actions[bot]` (the name of a workflow's own token) was the last
to write and that begins with `<!-- loom:answer`, or the factory's reason for writing no design (`<!-- loom:no-design`,
which the flow `propose` writes, see [factory-loop.md](factory-loop.md)). The agent is told an answer as the factory's, and the
reason as "The factory wrote no design for this Task, and said why", which is no answer and names no comment that was read. The mark alone proves nothing, since
anyone can copy it, and `github-actions[bot]` is any workflow's name in any repository, so it counts only in loom, where every
workflow is loom's. A comment of the factory that anyone edits is told as that person's, or left out. The step then needs an
issue. Only the Task's own issue is read, not the one above it, nor any pull request.

With `issue-conventions: true` the agent is told loom's conventions on issues: the section "Issues" of `docs/conventions.md`, from its
heading `## Issues` to before the next heading of that level, whole and word for word, and no other section. It comes right
after the step's instructions, before the repository's `FACTORY.md` and the issue, with a line that says that it holds for
this work whichever repository it is in. It always comes from loom's `main`, like the definition and the prompt, never from the
commit that the step works on, so it is the same in a repository without conventions. When loom's `main` has no
`docs/conventions.md`, or none with that section, the act job fails before the agent starts, its log says what is missing, and
nothing is handed back. A step that doesn't ask is told nothing of the file. The steps `split` and `propose` ask, and define
no Story, Task or change of their own.

With `sub-issues: true` the agent is told, after the issue (and its discussion), each of the issue's sub-issues, open and
closed (100 at most, which GitHub allows), with its repository and number, its state (open, closed as completed, as not planned or as a duplicate), its
title and its text; an issue without any is told "The issue has no sub-issues." A sub-issue is left out in title and text,
with the number and state told, and the prepare job's log names who wrote it and nothing of what they wrote, when
someone without Write in loom, or a user that GitHub no longer knows, was the last to write it. The one exception is an
issue in loom that `github-actions[bot]` was the last to write: loom's own workflows filed it. When GitHub refuses the
sub-issues, the prepare job fails with GitHub's message and uploads nothing.

An issue that names an OpenSpec change under `## Change` stands for that change (but see
[the step that proposes](#a-step-that-proposes)): the agent is told the
change's proposal, specs and task list from the step's commit, in place of the issue's title and text
([factory-loop.md](factory-loop.md#what-the-agent-is-told)). The steps `propose` and `discuss` are told the issue's title and text,
whatever stands under `## Change` (`propose` is also told the discussion, after them). The change is in `openspec/changes/<change>/`. Every
step but `implement`, `propose` and `discuss` also finds it in the archive of the commit, `openspec/changes/archive/<date>-<change>/`
(the latest, when it was archived more than once), so that a review of the commit that archives its change still has it;
one beside the archive comes first. `implement` doesn't, so that nothing is built twice. The run stops there when the
commit lacks the change. The act job's log shows all that the agent is told.

For the step `implement` the run also stops when the change is outdated: a requirement that it modifies, removes or
renames has another text in the step's commit than in the commit that last edited the change's folder (spaces and line
breaks don't count). The change was written from the older text, and archiving it would take the edit away. prepare
asks GitHub's API for that commit and for the spec as it was then, since its checkout has no history, and its log names
each such requirement with its spec and links the commit. Bring the change up to date: compare the requirement on `main`
with the change's, then edit the change's folder (a line in its proposal that says it was compared is enough). A change that only adds
requirements, or whose requirement or spec wasn't there yet, isn't stopped. If GitHub refuses to give the history, the run
stops with GitHub's message.

In a repository whose `catalog-info.yaml` on `main` doesn't carry the label `tunnel49.net/unsigned-tasks: allowed` on a `Location` of its name, the prepare job stops at a Task that no admin or maintainer
has approved, before it signs in to Google Cloud, with the message of `.github/actions/signed-task`. That goes for every step but
`propose`, `record`, `discuss`, `split` and `trial`. What to do then:
[factory-loop.md](factory-loop.md#the-flows).

A Step that needs a signed copy of its Task (`SIGNATURE_NEEDED=true`, which the job gets from the workflow; `prepare` doesn't look it
up) doesn't read the issue. Its agent is told the title, text and artifact `Change` of the copy, from `SIGNED_TITLE`, `SIGNED_FILE` and
`SIGNED_CHANGE`, character for character, or that the Task changes no specification. An OpenSpec change that the text names is only
text: no file of it is handed on, the pull request's Why only links the Task, and nothing is archived. The title of the pull request
and the commit message are the approved title too. With the discussion, it is told that the title and text are the approved ones, not
when they were last written; the step `fix` is told the pull request's texts after the Task as usual. Without a copy, or when
`SIGNATURE_NEEDED` is neither `true` nor `false`, the job fails and uploads nothing. Everything below holds for the other Steps.

The issue is used only when someone with at least the role Write in loom was the last to write it: to
open it, change its text or rename it. A later change by anyone else stops the next run. The role that
counts is the one in loom, whichever repo the issue is in: the job's token can't read roles elsewhere.
Write in loom is only given to those trusted with its code, the account loom's own Claude sessions use
among them, so an issue one of them files can be worked on as it is.
The one exception is an issue in loom that `github-actions[bot]`, the name of a workflow's own token, opened and that nobody
has changed or renamed since: loom's own workflows filed it, so a Task the factory filed needs no edit. If anyone, that name
included, changes it afterwards, the rule above applies to whoever did. An issue in another repository, or one that another App or an account
named `github-actions` opened, is not an exception.

## A step that reviews

`review` answers one question about one commit: when this change first runs for real, what will fail? A trial on 62 of
our merged pull requests chose the question and the model, Opus 5.6. The flow starts it with the issue,
the repo and the commit.

- **What it says of the result:** `result: findings` in its definition. Without it, a step's result is a patch.
- **What the agent sees:** the whole commit, and `change.diff` in the root, which prepare makes: what the pull request
  changes from `main`: from the commit where it left `main` to this one, as GitHub's compare API names it, which prepare
  fetches (`git fetch --depth=1`) when the checkout lacks it. For a commit on `main` it is what that commit changed from
  its parent. When GitHub doesn't say where the commit left `main`, prepare fails. It can write anywhere in its copy and in `/tmp`; only its findings are handed back.
- **What it hands back:** a list of findings, each with a weight (`block`, `soon` or `note`), a place and the
  problem. Claude Code holds the model to that form (`--json-schema`, the schema is in `internal/findings`). There is no
  verdict: in the trial it said "merge" for more than half of the changes that later failed.
- **What finalize does:** checks the form, and shows the count and each `block` and `soon` on the run page. It opens
  nothing, and signs in as the App only to comment what was found on the pull request. The run's artifact `review` holds `review.json`: the `repository`, the `commit`, and the
  `step`, whether the reviewer was given the Task's discussion (`discussion`), and the
  number of `block`, `soon` and `note`. The run page says too whether it was.

Three reviewers look at the same commit, each a file in `config/sandbox/` (loom#612):

- `review` is asked the question above, on Opus 5.6.
- `review-general` is asked for any problem that matters (bugs, wrong logic, security, broken error handling), on Opus 5.6,
  and is told a few facts about the live setup that no file shows. `review` is not told them.

- `review-with-history` is asked what `review` is, word for word, on the same model and files, with a paragraph more: it is
  told the Task's discussion (`discussion: true`), which the agent that wrote the change never saw, and a commit that goes
  against something settled there that the change doesn't mention is a finding (loom#487). `review` is not given it.

All three have the effort `high`, hand back findings and read the same files.

A fault that shows only after its pull request was merged is noted in the list "Faults that all reviewers missed" in [the count on loom#169](https://github.com/tunnel49/loom/issues/169#issuecomment-8054118723), and the question of `review` on a second model comes back, by a revert, once that list shows a clear pattern that a second model is likely to catch: several faults of one kind, not a single case.

A review stays on the model its definition names. Claude Code is started with the setting `switchModelsOnFlag` as `false`
(`--settings`), so that when the API refuses a request for safety, it doesn't go on with another model and the findings
aren't commented as those of the reviewer that refused. The act job then fails, says which model refused, and uploads
nothing; a build goes on without that reviewer, with the warning it gives for any review that failed. The steps that hand
back a patch start with no such setting.

The findings don't fail the step. They are public, in the act job's log and on the run page, so the step is only for the changes of loom, loom-e2e and dialekt
until it is settled where other repos' findings go ([#169](https://github.com/tunnel49/loom/issues/169)).

## A step that discusses

`discuss` answers what people wrote on an issue, for every type of issue. Its definition is `config/sandbox/discuss.yaml`, spec
`discuss-step`.

- **What it says of the result:** `result: answer`. A step's result is then neither a patch nor findings.
- **What the agent is told:** the issue's title and text and the whole discussion (`discussion: true`), with the factory's own
  earlier answers in it, told as the factory's, and the address of each comment. The issue's text is told also when it names
  an OpenSpec change, which the commit may not have yet. The last answer of the factory names the comment up to which it had
  read, and the agent takes up what came after.
- **What the agent sees and can change:** the whole repository, to read. Nothing is writable. The model is Opus 5.6.
- **What it hands back:** an answer, with four lists, each of which may be empty: `replies` (what somebody asked, and the reply),
  `understood`, `questions` (each with the option the agent suggests) and `open`. When all four are empty, nothing needs an
  answer. Claude Code holds the model to that form (`--json-schema`, the schema is in `internal/answer`), and the agent has the tools
  Bash and Read. Unlike a review the step may go on with another model after a refusal, and it hands on no report.
- **Its prompt:** `config/sandbox/prompt-answer.md`, beside `prompt.md` and `prompt-findings.md`.
- **What the jobs do:** the act job uploads `answer.sealed`. Finalize checks the form, shows the answer on the run page (or says
  that nothing needs one), and fails when the form is wrong. It never signs in as the App: every sign-in in `finalize.yaml` asks
  for `patch` or `findings`, so with an answer the job has no token that can write, pushes nothing and writes no comment. It
  leaves `answer.json` in `UPLOAD_DIR`: the four lists, `needed`, and `read_to`, the address of the newest comment that
  the agent was given, empty when it was given none. `read_to` can't come from the agent: the prepare job hands it on
  encrypted (`read-to.md.sealed`) and the act job passes it on unopened, as it does the name of the change. A comment that is
  edited after it was read isn't noticed by it.
- **The artifact `answer`:** `finalize.yaml` uploads `UPLOAD_DIR` as the artifact `answer` when the check's output `result` is
  `answer`, as it does for `review`. It isn't encrypted, since it holds only the checked
  answer, which is meant for a public comment, and a comment's address.
- **Reviewers:** a build's reviewers are the steps whose result is `findings`, so a build doesn't run this one.
- **Started by:** the flow `discuss` ([factory-loop.md](factory-loop.md#the-flows)), which writes the comment.

## A step that splits a Story

`split` makes the Tasks that one of loom's Stories needs. Its definition is `config/sandbox/split.yaml`, specs `split-step` and
`story-split`.

- **What it says of the result:** `result: tasks`, the fourth kind beside a patch, findings and an answer.
- **Its cases first:** the agent first goes through the cases that the Story's text tells of, things that really happened to
  somebody, and says as `cases` what happened to whom and what would have happened instead if the Story had been done. It makes up no case.
- **When it turns a Story down:** when no case is left once it takes out those that would have gone the same way, those that something
  else than the Story's own sub-issues has put right already, and those where the text doesn't tell what it cost somebody (it says what is
  missing), and when it holds more than one Story
  (then it says that it is a Proposal, and names the Stories). It says why as `turned_down` and hands back no Task and no question.
  Otherwise `turned_down` is empty.
- **What it asks and what it assumes:** where the Story leaves something open, also a choice that nobody has made yet, the
  agent settles it as it suggests and builds the Task on that, saying so under `assumes`. It asks, and leaves out every Task
  that depends on the answer, in two cases only: the work would go against a decision that is made, or it belongs in another
  repository.
- **What the agent is told:** loom's conventions on issues (`issue-conventions: true`), the Story's title and text, and its sub-issues (`sub-issues: true`, see
  [the issue a step works on](#the-issue-a-step-works-on)), so that it hands back only what they don't cover.
- **What the agent sees and can change:** the whole repository, to read. Nothing is writable. The model is Opus 5.6.
- **What it hands back:** an object with `cases` (a list of texts), `turned_down` (a text) and the lists `tasks` and `unclear`, all required and
  each list possibly empty. `cases` may be empty only when the Story is turned down; `turned_down` is empty unless it is, and then `tasks` and
  `unclear` are empty. A text of white space alone counts as empty. A Task has
  a `title`, what it `gives` the Story, what it `assumes` (each thing it takes as settled that the Story leaves open, with why, and what the Story knows of things outside the repository;
  the list may be empty), what `must_hold`, when it is `done_when`, its `change` (the name of its OpenSpec change)
  and the changes it comes `after`, which may be none. `unclear` holds the questions that a person has to answer, each with a `suggestion`. No text in them is
  empty and no other name is taken. Claude Code holds the model to that form (`--json-schema`, the schema is in
  `internal/tasks`), and the agent has the tools Bash and Read. Like `discuss`, the step may go on with another model after
  a refusal, and hands on no report.
- **Its prompt:** `config/sandbox/prompt-tasks.md`, beside `prompt.md`, `prompt-findings.md` and `prompt-answer.md`.
- **What the jobs do:** the act job uploads `tasks.sealed`. Finalize checks the form (a change that OpenSpec wouldn't take as a
  name, two Tasks for one change, a Task after itself or after a later one, a Task without `assumes` or with an empty text in it, a question without a suggestion,
  neither a case nor a reason for turning the Story down, an empty case, a reason together with a Task or a question, a missing `cases` or `turned_down` are wrong), shows
  the cases, the Tasks and what is unclear on the run page, or why the Story is turned down, or says that there is nothing to file, and fails when the form is wrong. It
  never signs in as the App: every sign-in in `finalize.yaml` asks for `patch` or `findings`, so with Tasks the job has no
  token that can write. It leaves `tasks.json` in `UPLOAD_DIR`.
- **The artifact `tasks`:** `finalize.yaml` uploads `UPLOAD_DIR` as the artifact `tasks` when the check's output `result` is
  `tasks`. It isn't encrypted: it holds only the Story's cases, why it is turned down if it is, the checked Tasks and what is unclear, which are meant for public issues.
- **Started by:** the flow `split` ([factory-loop.md](factory-loop.md#the-flow-split)), which files the Tasks.

## A step that proposes

`propose` writes the OpenSpec change that a Task names, so that a person can decide on it before the factory builds it.
Its definition is `config/sandbox/propose.yaml`, spec `propose-step`.

- **What the agent is told:** the Task's title and text, and the name of its change, whether or not the commit has that
  change yet. It never gets the change's files in their place. The prepare job stops when the issue has no `## Change`
  with a change's name. The definition says `discussion: true`, so the agent is also told the Task's discussion, after
  the text, as [above](#the-issue-a-step-works-on) (what it was when the step started; a later comment doesn't reach the
  change). It is asked to write into the change what people settled there, since the agent that builds the change gets
  the change alone. Where the discussion and the Task's text differ, what a person wrote last counts, and the agent
  reports the difference. What the factory wrote is a suggestion until a person agrees, and so is what `t49-wren` wrote,
  the account that Claude's sessions write with. The agent also writes nothing,
  and reports what a person has to decide, when a question that the work can't go on without is still open in the
  discussion.
- **What the agent sees and can change:** the whole repository, decision records and archived changes included. It can
  change what is under `openspec/changes/` and nothing else, and the step's policy allows the same.
- **What finalize checks:** the patch must change only files in the folder of one change, directly under
  `openspec/changes/`, so none in `archive/` and no second change.
- **What the agent hands back:** with `pull-request: true` in its definition, Claude Code's `--json-schema` makes it hand back,
  as `structured_output`, its `report` and, when it changed files, a `pull_request` with a `title`, a `what` and a `why`
  (spec `step-result`, internal/prtext). The schema holds the title to 1 to 54 characters without `#` and `@`, so that the
  agent corrects it while it runs, with 20 tries, and the What and the Why to be non-empty. The schema can't know whether files were
  changed, so finalize checks the rest. The act job uploads the three texts, encrypted, as `texts.sealed` beside the patch
  and the report, with a key made before the agent starts. An agent that changed nothing hands back its report alone.
- **What it opens:** a pull request titled `docs: ` and the title that the agent handed back, never cut, from the branch
  `propose/<issue>-<title>`. Its What is the agent's What, then the link to the design's page if the change has a
  `design.md`; its Why is the agent's Why, then a paragraph that links the Task and says that merging approves the change
  to be built. It refers to the Task with `Refs owner/name#7` in its last paragraph and doesn't close it: the pull request
  that builds the change does.
- **Merging:** `factory-merge.yaml` never merges it, in any repository. A person approves it.
- **When the agent writes nothing:** if the Task takes more than one change, or rests on a choice that no decision record
  settles, the agent leaves the files alone and its report, at the end of its output in the act job's log, says how to
  split the Task or what a person has to decide. Finalize then fails on a patch that changes nothing.

The repository's own ci runs OpenSpec's validation on the pull request. The agent's image has OpenSpec, so the agent can run `openspec validate --all --strict` itself, as loom's `FACTORY.md` tells it.

## A step that records

`record` writes the decision record for the decision that an issue settles, so that a person can approve it: merging its
pull request makes the decision. Its definition is `config/sandbox/record.yaml`, spec `record-step`.

- **What the agent is told:** the issue's title and text, also when the issue names an OpenSpec change. Comments
  aren't read, so the outcome of the discussion has to be in the text.
- **What the agent sees and can change:** the whole repository. It can change what is under `docs/decisions/` and
  nothing else, and the step's policy allows the same. That holds the record, the line in the list of
  `docs/decisions/README.md`, and the first line of a record that this one replaces. Two records written at the same
  time can get the same number; the person who approves the second sees it.
- **What the repository needs:** a `docs/decisions/README.md` with its rules for records. Without it the agent has no rules
  to follow and no folder to write in, and the run fails.
- **What the agent hands back:** the same as for `propose`: its report and, when it wrote a record, the title, What and Why of
  the pull request.
- **What it opens:** a pull request titled `docs: ` and the title that the agent handed back, never cut, from the branch
  `record/<issue>-<title>`. Its What is the agent's What; its Why is the agent's Why, then a paragraph that links the issue
  and says that merging makes the decision. It closes the issue with `Closes owner/name#9` in its last paragraph.
- **Merging:** `factory-merge.yaml` never merges it, in any repository. A person approves it.
- **When the agent writes nothing:** if the issue doesn't settle the choice or settles more than one, the agent leaves
  the files alone and its report, at the end of its output in the act job's log, says what is open. Finalize then fails
  on a patch that changes nothing.
- **Started by:** the flow `record` ([factory-loop.md](factory-loop.md#the-flows)).

## A step that fixes

`fix` puts right a pull request that the factory opened. Its definition is `config/sandbox/fix.yaml`, spec `fix-step`
(result: spec `step-result`). It opens and allows the same as `implement`; only its instructions differ.

- **Inputs:** the step, the repo, the issue, and as the commit `refs/pull/<number>/head` or a commit's ID. prepare reads the
  ID with git.
- **Which pull request:** the open one to `main` whose head is that commit, that `tunnel49-loom-finalize[bot]` opened for
  the issue from a branch `implement/<issue>-…`. For any other commit, or with no issue, the prepare job fails before
  the agent starts, names the commit and uploads nothing.
- **What the agent is told:** what `implement` is told of the issue, and after it each comment on the pull request, each
  comment on a line of it and each review's text that was last written after its newest commit, word for word, oldest
  first, with who wrote it and the file and line if it has them. Only text that someone with Write in loom was the last
  to write counts, as for an issue (an App has the role `none`); the log names whose the others were, and none of their
  text. After them it is told the name of each check that failed or ran out of time in its latest run on that commit, and the
  log of each that ran in GitHub Actions (`GET /commits/{sha}/check-runs`, `GET /actions/jobs/{id}/logs`, where a check run's
  `id` is its job's); of a log over 32 KiB, the end from the start of a line, with a note that the beginning is left out. Many
  long logs get less each, 64 KiB together, since the whole prompt is one argument of the agent's command and Linux allows it
  128 KiB. A job that ran out of time ends as `cancelled`; only its annotation says so (`GET /check-runs/{id}/annotations`). A
  check of another App is named, with a note that it has no log. GitHub answers for a log with a redirect to another host,
  and the token isn't sent there. The run stops when no text is left and no check failed; the log names the checks still
  running. A refusal by GitHub of the checks or a log fails the job with its message. The newest commit's time is its `committedDate`.
  GraphQL gives the last editor of each text; REST doesn't. A thread of more than 100 comments on a line stops the run.
- **The reviewers' threads:** before all that, it is told each unresolved review thread that `tunnel49-loom-finalize[bot]` started,
  whatever its age, with its file and line (or that it has none, or one of an older commit), and what that App and people with Write in loom wrote in it,
  the oldest first, with who wrote it. An App's text counts only there; others' texts in it are left out, and the log names
  them. Such a thread is enough for the step to run. Each is told with the ID of its first comment (`thread <ID>`).
- **What the agent hands back:** with `answers: true` in its definition, Claude Code's `--json-schema` makes it hand back, as
  `structured_output`, its `report` and an `answer` for each of those threads: the `thread` ID, a `state` and its `words`.
  `fixed` says that its change puts right what the thread says. `person` says that a person has to decide: it thinks the
  finding is wrong, or that it asks for something other than the approved change. The act job uploads the answers, encrypted,
  as `answers.sealed` beside the patch and the report, which is the form's `report`. With no open thread the list is empty.
- **The answers in the threads:** after it has pushed, finalize writes each answer in its thread (`POST
  /pulls/{n}/comments/{id}/replies`, with the ID of its first comment): fixed or for a person, a link to the commit and to the
  run, and the agent's words in a code fence they can't close, cut after 16 KiB. It resolves (`resolveReviewThread`) a
  `fixed` thread, and only one that is open on that pull request, that `tunnel49-loom-finalize[bot]` started and that nobody
  else has written in or edited; an ID that is none of those is left out with a warning that names it. A thread without an
  answer stays open, and a warning links it. An answer or a resolving that GitHub refuses is a warning with its message, not a
  failure. That a thread is fixed is the agent's word; the review of the new commit checks it, and a fault still there comes
  back as a new thread. **People resolve** the threads that are for a person, the ones they wrote in, the ones that
  another App or a person started (such as those for what a person has to try), and every one the agent left unanswered.
- **What it opens:** nothing. finalize pushes the patch as one commit, `fix: <the issue's title>`, on the step's commit to
  the pull request's branch, never forced, and comments the agent's report there. The title and description stay. If the
  pull request has moved or is closed by then, nothing is pushed and the job fails. The artifact `pull-request` names the
  pull request, the pushed commit, `fix` and the issue.
- **Merging:** `factory-merge` merges only a commit whose parent is on `main`, so a fixed pull request waits for a person.
- **Not yet:** nothing starts the step but a person ([#536](https://github.com/tunnel49/loom/issues/536)).

## The approved change

Spec `approved-change`. In a repository whose Tasks are signed, the signed copy of a Task may hold a change to the specifications
(`dialekt/`), which is approved with the Task. The factory puts it in; loom knows nothing of the format: the program
that runs `dialekt put` does, and it writes nowhere but in `dialekt/`.

- **What the jobs are given.** `PUT_CHANGE`, in the environment of `prepare` and of `finalize`, is the path of that program, empty
  when there is nothing to put in. It is started in the root of a repository's files with two arguments, the number of the Task
  and the absolute path of a file with the approved change. When it refuses (exit code not 0), its standard error is in the
  job's error. The workflow lines and the action that hand it over are written by a person.
- **`prepare`.** For `implement`, `fix` and the reviewers, for a signed copy with a change, it puts the change into the files of a commit on
  `main`, never into those of a pull request: for `implement` the Step's own commit, in place; for `fix` and a review of a pull
  request, the commit where the pull request left `main`, which it asks GitHub for and fetches (the reviewers' `change.diff` needs
  it too). From there all of `dialekt/` but the `README.md` files goes into the files that the agent gets, so a change from an
  earlier approval is gone and a change that the pull request has is in once. The `README.md` files are the pull request's
  own; for `implement` they are the change's, since the commit is on `main`. A review of a commit on `main` gets the
  commit as it is. A copy without a change, and a Task that needs no signature, put in nothing, and the program isn't started.
- **What stops a Step.** A change that the program refuses, or no program while the copy has a change, fails `prepare` before
  anything is uploaded; the run's page has the program's message, escaped so that no line acts as a workflow command.
- **What goes on.** For a Step that hands back a patch, `prepare` seals the approved text and the commit on `main` that it went
  into as `approved-change.sealed`, and sets the output `approved-change` of its step `seal` to the SHA-256, in hex, of that.
  The act job passes the file on unchanged, as it does `change.md.sealed`. `finalize` gets the SHA-256 as `APPROVED_CHANGE`, in
  the environment of the part that checks the patch.
- **`finalize`.** After the patch has passed the policy, which is for the agent's patch alone, it puts the approved change in again with `PUT_CHANGE`
  into that commit on `main` (for `fix` it fetches it from GitHub, with no token: the repositories are public), and leaves all
  of `dialekt/` as that gives it in the index, beside the patch: the pull request gets one commit. It never asks for the signed
  copy, since a newer one may be there. The `README.md` files are the patch's; for `fix` the pull request's, for `implement` the
  change's where the patch left them alone. It fails, and pushes nothing, when exactly one of the file and `APPROVED_CHANGE` reaches
  it, when the SHA-256 differs, or when the program refuses. An empty patch of `implement` fails as
  before; an empty patch of `fix` passes when the approved change alone changes the pull request.
- **What the agents can change.** `implement` and `fix` read all of `dialekt/` in each sandbox and change only a `README.md` there (`/dialekt/**/README.md`
  is in `writable` and in `policy.allow`, `/dialekt/` in `readable`). The folder isn't open whole, since the agent could then delete and
  rename what is in it: it can add a `README.md`, and can't delete one. A folder that holds a `README.md` is open for more
  than that file, so the agent can add another file beside it there; the policy refuses it in `finalize`, as it refuses a patch that changes
  a specification.
- **`fix` starts for a new approval.** When the commit of the pull request doesn't have the change as it was approved last (what `dialekt put`
  writes differs from its `dialekt/`, but for the `README.md` files), that alone is enough for `fix` to run, and its agent is told so.

## Three jobs, three VMs

A step runs as three GitHub Actions jobs, four when its checks need code run (a verify job,
see [Checks](#checks-what-the-result-must-show)). Each gets a fresh GitHub-hosted VM, and only workflow
artifacts pass between them.

| Job | Trusted? | Holds | Does |
|---|---|---|---|
| prepare | yes | `contents: read`, `id-token: write` for the KMS identity, checkout with `persist-credentials: false` | Checks out the commit, reads the issue, builds the workspace from it (no `.git`, no history, no remote, no secret-bearing files, no symlinks or special files), packs it (regular files with git's modes, the same bytes for the same tree), with the Go modules it needs, and records the archive's SHA-256 as a job output |
| act | the job yes, the agent no | `permissions: id-token: write` only, for the KMS identity; the model credential, given to the model proxy only | Unpacks the workspace, builds the agent's view (only the readable and writable paths) and the full view for `run-tests`, builds the agent's view a second time to compare with, starts the proxies and the agent's container, and when it has stopped makes the patch in a second throwaway container and hands back only that |
| verify (only when a check runs code) | the job yes, the tree's code no | `contents: read` and `id-token: write` for the KMS identity, nothing else | Checks out the commit itself, decrypts the patch (its job needs the run's artifacts) and applies it in a throwaway container, runs finalize's policy checks first (they run no code) and stops on the first failure, then runs the definition's collectors against the tree before and after in containers with no network, hands back only the facts (see [Checks](#checks-what-the-result-must-show)) |
| finalize | yes | the token to push and open the PR (no `workflows` permission); the KMS identity | Checks out the same commit itself (never trusting the act job for "what went in"), applies the patch, checks the result against the definition (the policy, then the checks' rules over the facts), commits, pushes only to the step's own branch as a fast-forward of the commit prepare recorded (never a force-push, never `main`; its App bypasses no ruleset), opens the PR |

Finalize treats the patch as data. It never runs anything from it: no build, no hooks, no
scripts. It checks paths, applies and pushes. The agent's code is never made "safe" here; it is
reviewed on the PR like any other change. What this design keeps safe is our own tooling: no
trusted step may follow, run or copy anything the agent made.

**What crosses between jobs: a patch, not the workspace.** No trusted step on the VM runs git on
the agent's files. git runs in a throwaway gVisor container of its own (`internal/patch`), once the
agent's has stopped, with no network and configured so that nothing in the workspace (its own
`.git`, attributes, ignore files, hooks, filters) can change what it does. It gets two folders, both
read-only: the workspace, and the agent's view as it was handed in, which the act job builds a
second time from the same commit and definition and the agent never gets. Any entry named `.git` is
rejected first; then git makes a binary diff between the two, without rename detection. The
container can read files the agent made unreadable, so that is not a failed step.

Its image is Docker's official `buildpack-deps:trixie-scm`, which holds git, pinned by digest in
`internal/patch`. git's repository is in the container's memory, 2 GB at most; an agent that writes
more than fits there gets a failed step and no patch.

The container's only output is the patch, which is encrypted before upload (below). git records a symlink as a link, its target as
text, and never follows it, so a link such as `notes.txt -> /proxy/env` reaches finalize as one
visible line, never as the contents of what it points to. The workspace itself is never uploaded
or walked by a tool that follows links.

**Finalize decides on the result, not on the patch text.** Before anything is written, it
refuses a patch that names `.git` in any path component or writes through a link, and applying
may change nothing but tracked content of the checkout (no option that loosens git's own path
checks). Then it applies the patch to its own
checkout of the commit, then lists what changed in that checkout, with each entry's mode, and
checks the list against the definition:

- every changed, added or deleted path matches the policy's `allow` patterns;
- symlinks, submodules and changes of mode are checked like any change, by the policy: a link
  or executable only matters where something names its path, which the policy already limits.

Reading the result instead of the patch's own headers means quoting, renames or a crafted patch
can't make a path look like another. A patch that changes nothing is rejected too. The pushed files get their modes from git (`100644` or
`100755`), never from the sandbox. Any check that fails rejects the whole patch and stops the step before the push; nothing is
filtered out to push the rest.

**Every artifact is encrypted, but for the one that names the pull request, the one that counts findings, the one with a checked answer, the one with checked Tasks and the one with the reason why `propose` wrote nothing.** Artifacts exist so later stages can read them; encryption exists
only to keep secrets from leaking to third parties, since in a public repository anyone signed in
to GitHub can download a run's artifacts. Every artifact is treated the same: the workspace, the patch,
the facts, and the output of a step that read anything non-public are all encrypted before upload. The
artifact `pull-request` isn't: it says only what is public on the pull request. Nor is `review`, which holds no
finding's text, nor `answer`, which holds the checked answer, meant for a public comment, and that comment's address, nor `tasks`, which holds the Story's cases, why it is turned down if it is, the checked Tasks and what is unclear, meant for public issues, nor `no-change`, which holds the agent's report when the step `propose` changes nothing, meant for a public comment. Envelope encryption with
AES-256-GCM (a fresh data key and nonce per file), the data key wrapped by a symmetric Cloud KMS
key declared in Tackler and reached through Workload Identity Federation (no key in GitHub). Each
job fetches its own run's artifacts, so a file from another run would take a broken pipeline; files
are not bound to their run. The key's name is in `settings.env` on the branch `environment` (`docs/setup.md`, "Settings"). The prepare job
uploads `workspace.tar.sealed` and `definition.yaml.sealed` (`internal/prepare`,
`internal/envelope`); when Cloud KMS refuses, it uploads nothing. The act job (`internal/act`)
unpacks the workspace only once it is decrypted and its SHA-256 is the one prepare gave as its job
output.

Any trusted stage of the pipeline may encrypt and decrypt, and the jobs after the act job must: verify and finalize decrypt the patch to do their work. The identity is bound to GitHub environments restricted to `main`, one per job and named after it (`prepare`, `act`, `verify`, `finalize`), since GitHub's
OIDC token names no job. Google Cloud enforces the restriction itself: its provider refuses a token
from any other branch, whatever the environment's own rules say. The agent's container gets no credential and no token request
variable. An agent that reads another stage's output (trace analysis, for example) does so through
the sandbox like any other agent step. Test: the uploaded files aren't plaintext.

The act job makes the data keys for its result and its report, and has Cloud KMS wrap them, before the agent starts, and
makes no call to Cloud KMS after. Its sign-in to Google Cloud is derived from GitHub's token and lasts five minutes, while
an agent may work for longer. Each file still gets a data key of its own, used once. Until they are used the keys are only in the
memory of the act job's process; the agent's container and the patch's never get them, and they are never written to disk or
printed. When Cloud KMS refuses, the job fails before the agent has cost anything.

The act job uploads `patch.sealed`, or `findings.sealed` from a step that reviews, `answer.sealed` from one that discusses, or `tasks.sealed` from one that splits a Story, as the artifact `result`,
once the step's command has succeeded; when the command fails or Cloud KMS refuses, it uploads nothing.

The finalize job (`internal/finalize`) checks out the commit whose SHA prepare gave as a job output,
since `main` can move while the agent works, reads the definition from its own checkout of loom, and
decrypts the patch. What it found is one annotation on the run page: the files the patch changes, or
why it is rejected.

When the step works on an issue and its patch has passed, the job signs in as the App
`tunnel49-loom-finalize`, with a token for that one repo that can write contents and pull requests. It
commits the checked index on top of the step's commit, pushes it to `<step>/<issue>-<slug>` and opens a
pull request to `main` that closes the issue and follows [the conventions](conventions.md). A step can't
run again on an issue while that branch exists: its push would be refused. The App has no private key.

The run then hands on the pull request for the workflow that is to merge it
([weave#38](https://github.com/tunnel49/weave/issues/38)): its artifact `pull-request` holds
`pull-request.json`, with the `repository`, the `number`, the `commit` (the full ID of the one the job
pushed), the `step` and the `issue`. The branch and the pull request's author don't say which commit that was, since anyone with
write access can push more to the branch. A run that opens no pull request has no such artifact.

## An image and definitions for each sandbox

**A definition names its image.** The field `image` is the name of a file in `config/sandbox/` that holds one image by its
digest, in the form of `agent-image`. A definition without the field gets `agent-image`. The act job checks and pulls that
image only, with the same check for every image: built by a workflow on loom's `main`. The prepare job fails, naming the
file, when a definition names an image that has no file, and nothing is uploaded. The name has the form of a change's name
(`definition.ChangeName`), so that it can't be a path.

**A step can have a definition for each sandbox.** The input `sandbox` of `sandbox.yaml` reaches the jobs as `SANDBOX`. A step
started with it runs with `config/sandbox/<step>-<sandbox>.yaml`, and `finalize` checks what it hands back against the same
file; a step started with none runs with `config/sandbox/<step>.yaml`, as before. Prepare fails, naming the file, when there
is none. The step keeps its name, so branches, titles and the rest that depend on it stay as they are.

**A build workflow takes the Tasks of its kinds of code.** `config/build-workflows.yaml` holds, for each build workflow, the
kinds of code it takes (`takes: {code: [go]}`) and its `sandbox` when it isn't today's. No two workflows take the same
kind. A Task's issue says its kind on the first line that isn't empty under `## Code`, with or without backticks; an issue
without that heading counts as `go`. The flows `build` and `fix` read the issue and find the workflow before they start their
step, and start `implement` or `fix` with the workflow's sandbox as the input `sandbox`, and leave the input out when the
workflow has none. Every other step, the reviews included, is started in no sandbox. When no workflow takes the kind, or two
take it, or the issue can't be read, no step is started and the build fails and says why.

**A build can name its workflow.** The job takes the name of a build workflow, an entry of `config/build-workflows.yaml`, from
`WORKFLOW` in its environment. The flow `build`, and the flow `task` when its design or build is due, then runs `implement` in
that workflow's sandbox, or in none when it has none, whatever `## Code` says. The name goes into the flow when it starts and
stays with it; it isn't written into the issue, and the next build of the Task has none unless it names one. A name that isn't in
the file starts no step, and the run fails and names it and the workflows there are. When `WORKFLOW` is empty or not set,
`## Code` decides as above. The flow `fix` goes by `## Code` alone, also for a pull request whose build had a workflow named.
A flow that a lost job left goes on with the workflow it was started with; the next job takes it for its own only when it names
the same one (or neither names one), and otherwise finishes it first. The form of `build.yaml` has the field `workflow` for the
name. The inputs `sandbox` in
`.github/workflows/sandbox.yaml` and `finalize.yaml` and `SANDBOX` in the jobs' `env` are set by a person; until then
nothing reads them.

## Merging without an approval

In the repositories on `config/factory-repositories.yaml`, none so far, `factory-merge.yaml` merges a step's
pull request without a person, except a proposal from the step `propose` and a decision record from the step `record`, which a person always approves. It is started with the ID of the sandbox run, takes the rest from what that run
handed on, and merges only when every condition of the spec
[factory-merge](../openspec/specs/factory-merge/spec.md) holds: above all that the pull request is still the one
commit finalize pushed, directly on the latest `main`, and that the repository's own ci passed on it. Otherwise
it merges nothing and says why, and the pull request needs an approval as any other.

Where the repository's `main` has a merge queue, the workflow doesn't merge: it puts the pull request in the queue
(`merge-async`, skipping the approval) and passes once GitHub says that it is in the queue or merged, and fails when
GitHub refuses or doesn't answer within 5 minutes. The commit may then sit on any commit of `main`, since the queue tests
it on the latest, and the title and text on `main` are the pull request's own. The run page says that the pull request is
in the queue, not that it is merged. Without a queue nothing changes.

It signs in as the App `tunnel49-loom-merge`, whose bypass covers the approval alone
([weave#38](https://github.com/tunnel49/weave/issues/38)). GitHub's own rules still stop a merge with a red
required check. The App isn't finalize's, since that job handles the agent's patch.
It trusts the identity token of a job in one workflow file, `finalize.yaml`, in a run of `sandbox.yaml` on
`main` that was started for a step and not by a push. The act job is in `sandbox.yaml` itself, which is what keeps it from
being the App
([setup.md](setup.md#the-app-of-finalize)).

**Where the pull request's Why comes from.** For a signed Task the Why only links the Task. When the issue names an OpenSpec change that the step builds, the Why is the
`## Why` of that change's `proposal.md` in the commit the step worked on, without its `Task:` paragraph, with the lines of
a paragraph or list item joined, followed by a link to the issue. Prepare, which reads the issue and the commit, finds it
and uploads it encrypted as `reason.md.sealed`; the act job passes the file on unchanged; finalize's first run decrypts it
to `reason.md` in `RUNNER_TEMP`, as it does the report, for the second. It never comes from the issue's text or from the
agent. When the issue names no change, for the step `propose`, or when the proposal has no reason, the file isn't
there and the Why only links the issue and says that it asks for it.

**How the pull request archives its change.** When the issue names an OpenSpec change and the step isn't `propose`,
prepare hands the change's name on as `change.md.sealed`, which the act job passes on unchanged. Finalize's first run, once
the patch has passed, archives the change in the commit it pushes, if the change is still beside the archive and every
task in its `tasks.md` is ticked. No agent takes part, and the files that the patch may change stay as they are. Finalize
merges the change into the specs with Go code of its own (`internal/finalize`), on an export of the index's `openspec/`
folder, and moves it to `openspec/changes/archive/<day in UTC>-<change>/`. It fetches and runs no package, and needs no npm,
Podman or Docker. It refuses a change that modifies, removes or renames a requirement that its spec lacks, adds or
renames to a name that the spec has, leaves out a scenario of a requirement it modifies, has a part that can't be read as
a change or a new spec without a Purpose, takes a spec's last requirement away, or whose folder in the archive is taken. When a task isn't ticked or the change
is refused, the change stays and the commit holds the patch's changes alone. The reason, with each unticked task or the reason for the refusal, is cut at 4 KiB, has its `#<number>`, `@`
and `://` broken so that it links and closes nothing, goes on the run page, and goes in `not-archived.md` in `RUNNER_TEMP`
for the second run, which puts it under "Not archived" in the pull request's description, in a code fence.

**Which models answered.** When the agent has stopped, the act job names on the run page, in a notice, each model in
the `modelUsage` of Claude Code's last line (more than one is no sign of a switch: Claude Code can ask a small model
for something of its own). When Claude Code printed a `model_refusal_fallback` line, which means another model went on
after a refusal, the run page also has a warning for each, and the report starts with the sentence
`After a refusal, <the other model> went on with the work of <the first model>.`, one for each switch, then the agent's own
words, or is that sentence alone when the agent left none. The sentence is the same each time but for the models, so that a
search on GitHub finds each such pull request. When Claude Code fails after that, the job fails as before and the warning
is on the run page. A refusal without a switch (`model_refusal_no_fallback`) is none of this, and a review never switches
(see above). Names that aren't made of letters, digits, `.`, `_` and `-` are left out.

**What crosses as text.** The act job sets no job output derived from the agent. The agent's report, the `result` of Claude Code's last line,
travels in the encrypted artifact as `report.sealed`, beside the patch; the act job uploads nothing if it can't
encrypt either. Finalize's first run, which has the key, decrypts it to `agent-report.md` in `RUNNER_TEMP`; the second,
which opens the pull request and has GitHub's token but no key, reads it from there and puts it in one comment on the
pull request, in a code fence the report can't close and cut at 16 KiB. It is a comment because the description
becomes the commit message on `main`, where a `Closes #1` in the report would count. When GitHub refuses the comment
the job still succeeds, with a warning on the run page.

The step `propose` also hands its report on when its patch changes nothing: the finalize job, which fails then as before, leaves it
word for word in `UPLOAD_DIR` as `no-change.json`, `{"reason": "…"}`, for the artifact `no-change` (spec step-result). It isn't
encrypted, since the flow's job has no key and the text is meant for the comment that the flow writes on the issue. It leaves
nothing when the job fails for another reason, when there is no report, or for another step. `finalize.yaml` uploads it, after
the step `check`, only when that step failed.

The one text of an agent that goes into a description, and so into the commit message, is the title, the What and the Why
of the steps `propose` and `record` (`texts.sealed`, decrypted by finalize's first run to `pull-request-texts.json` in
`RUNNER_TEMP`). The first run fails, and nothing is pushed, when one is missing or empty, when the title has more than 54
characters (60 with `docs: `) or names an issue, a pull request, a person or an address (`#`, `@`, `GH-1` in any case,
`owner/repo/issues/1`, `://`, `www.`), also with characters that nobody sees between its parts; it says which on the run page,
with no word of the agent's. A patch that changes nothing is said first. The second run checks again before it pushes. The
title is made one line, begins in lower case but for a first word such as HTTP or GitHub, and ends without a full stop. The What and the Why become one paragraph each: characters that
nobody sees are left out, and all white space becomes one space, so that no heading, `---` line or footer is left. What GitHub
would link or notify is broken with an ordinary space (`# 1`, `@ name`, `GH- 1`, `:// `, `www .`, `/issues/ 1`, `] (`, `< img`,
`& #35;`), and so are a backslash before punctuation, which Markdown would drop, and the words that keep ci from starting
(`[ skip ci]`), since a zero-width space can get lost and a backslash counts only as Markdown, while the commit message is read as
it is written. A backslash stands only before a first character that would make the paragraph a heading, a quote, a list or the
like. The text is changed by spaces and backslashes alone, so a person can read every word in both. Any other text from the agent (and the
Activity's result, which a later step may get as context) travels in the encrypted artifacts with a size limit, and
reaches finalize's steps through `env:`, never through `${{ }}` in a `run:` line.

**Where a review's findings go.** Finalize's first run passes the findings and leaves them in `review-findings.json` in
`RUNNER_TEMP`, as it leaves the agent's report. Its second part, `cmd/finalize comment-findings`, has GitHub's token and
no key. On each open pull request whose newest commit is the reviewed one, each `block` and `soon` finding becomes a review
thread, on the line it names where GitHub takes one, else on the file, and for a file the pull request doesn't change
(or a place that is no path) on the first file it changes. The thread names the reviewer and the weight, links the run,
and holds the place and text in a code fence they can't close, cut at 16 KiB. Only a path the pull request changes, and
a number, are taken from the place. A note gets no thread. The reviewer's comment, one per review, has the reviewer, a
link to its definition at the commit of loom the run checked out, the run, the count of each weight and how many are
threads. It holds the place and text, in the same kind of fence, only of the findings that got no thread. `main`
refuses a pull request with an open review thread (the ruleset `protected-branches`), so `soon` holds the merge as
`block` does. Whoever deals with a finding resolves its thread by hand, with a fix, or with an answer that says why not
or a link to an issue; this step resolves none, the step `fix` resolves those that it fixed (above). Two reviewers
that find one fault make a thread each, and a later review makes new ones. The token may write to the pull
requests of that one repository, not to its code. A comment or thread that isn't made, because no open pull request has
the commit or GitHub refuses, leaves the job green with a notice or warning on the run page. A second review makes a second comment.
When the App's sign-in fails, there is no comment and the job stays green too.

## Inside the act job

The job's own steps run as the runner user, which has passwordless sudo. They are our code,
pinned by commit SHA, and they run in two phases. **Setup**, the only steps with sudo: install
gVisor (`runsc`, from a pinned release checked against its published SHA-512), create the
`workspace` group and the workspace folder in it (setgid, so every file copied in takes that
group), put the runner user in the group, and let the runner user map that one group into its
containers (a line `runner:<workspace gid>:1` in `/etc/subgid`). **Drop:** stop Docker (the
runner process keeps the `docker` group it started with, so leaving the group would not take
effect, and reaching Docker is as good as root), then remove the runner's sudoers entry. The act
job then checks that neither answers, and fails before it opens the workspace if one does.
Every later step runs unprivileged: building the workspace (writable files are
writable by `workspace`, see Permissions), then rootless Podman, run by the runner user itself,
which starts the proxies, and the agent's container under `runsc`. Rootless Podman has no daemon
and no socket: whatever flags a step passes, a container gets no more than the runner user has,
and `--privileged` with the host's `/` mounted can't write it (tried on a hosted runner,
2026-12-17). No setuid program and no extra user are needed. Root is used only in setup.

Built so far: gVisor and the workspace group, by the action `.github/actions/sandbox-setup`. loom's
ci sets up its machine with the same action, so its container tests show that the setup works. The
act job's command is started through `drop-root.sh` beside that action, which does the drop and then
becomes the command: only a process started through sudo after setup is in the `workspace` group, so
the drop can't be a step before it. `internal/act` makes the check.

**If gVisor is escaped,** the agent is an unprivileged user on the VM: `runsc` runs in the runner
user's user namespace, and after the drop that user has no sudo and no Docker. It can still read
what that user can: the model token Envoy holds, and the job's OIDC request token, with which it
can act as the KMS identity until the job ends. The subscription token lives about a year, so an escape means that
token is compromised and must be revoked. That is the cost of trust assumption 1 for
the POC; the later fix is to keep the token off the VM (see the open points).

The verify job (see [Checks](#checks-what-the-result-must-show)) runs the agent's tests and the
mutants under gVisor too. It holds no model token and no push token, and its facts are quality
gates, not part of the boundary, so an escape there could at most skew the step's facts, which
the policy and the PR review still stand behind.

### The agent's container

Anthropic's hardened container, run under gVisor:

```bash
podman run --runtime=runsc --runtime-flag directfs=false \
  --uidmap 0:1:1 --uidmap 64000:2:1 \
  --gidmap 0:@"$WORKSPACE_GID":1 --gidmap 64000:2:1 \
  --group-add 0 \
  --cap-drop ALL --security-opt no-new-privileges \
  --read-only \
  --tmpfs /tmp:rw,nosuid,size=1g \
  --tmpfs /home/agent:rw,nosuid,size=2g \
  --mount type=bind,src="$SCRATCH",dst=/scratch \
  --network none --runtime-flag network=none \
  --memory 4g --cpus 2 --pids-limit 600 \
  --user 64000:64000 \
  --mount type=bind,src="$WORKSPACE",dst=/workspace \
  --mount type=bind,src="$PROXY_DIR/model.sock",dst=/run/proxy/model.sock \
  --mount type=bind,src="$PROXY_DIR/run-tests.sock",dst=/run/proxy/run-tests.sock \
  --mount type=bind,src="$HOSTS_FILE",dst=/etc/hosts,readonly \
  agent-image@sha256:…
```

- **Runtime:** gVisor. The agent's system calls go to gVisor's own kernel, not the VM's.
  DirectFS is off (`directfs=false`, for the tests' container too): gVisor's kernel opens no
  host file itself, and every file goes through its file proxy (the gofer). Least privilege:
  it keeps DirectFS flaws, known (loom#316, ADR 0015) and future, out of reach, at some cost
  in file speed, which matters little here: the agent's time goes to the model, not its tools.
- **User:** uid 64000 (the agent user), mapped to one of the runner user's subordinate uids, which
  no account on the VM has, so the agent owns nothing on the VM; files it adds belong to that uid.
  Only the `workspace` group is mapped in beside the agent's own; every other owner, the runner
  user included, shows as nobody. It is group 0 inside, the gofer's own group: a gofer that may
  connect to host sockets drops all its other groups, and could then not write the workspace. No capabilities, no sudo in the image, no container socket.
- **Image:** pulled by digest. It is built only by a workflow on `main` that no agent branch can
  change (`.github/workflows/agent-image.yaml`), from a lockfile (`npm ci --ignore-scripts`), and
  published to `ghcr.io/tunnel49/loom/agent` with GitHub's build provenance (`actions/attest`),
  which is checked before the image is pulled (`gh attestation verify`, naming loom, `main` and
  that workflow; `internal/container`). An image that fails the check, or can't be checked, is not
  pulled, so no agent starts from it. The digest to run is pinned in `config/sandbox/agent-image`;
  a newly built image is used once a pull request changes that file. The package is private, so
  the act job (`internal/act`) logs in with the organization secret `PACKAGES_READ_TOKEN`, which
  can only read packages; the login is for the check and the pull only and is then removed.
  It holds Claude Code, the Go toolchain (copied from the official `golang` image, pinned by
  digest), git, `jq` 1.8.2 (the release's `jq-linux-amd64`, pinned by SHA-256; `tests/run.sh` needs it)
  and Temporal's local server (the program `temporal` of Temporal's CLI, `/usr/local/bin/temporal`, which the image's
  `LOOM_TEMPORAL` names for the tests in `build/`), for tests that run them; and golangci-lint 2.16.0 (the release's
  `golangci-lint-2.16.0-linux-amd64.tar.gz`, pinned by SHA-256, in a stage of its own like Temporal's server; the image for Rust
  doesn't have it), which the hook that runs the tests uses and the tests of `internal/golangci` need. A Go test fails when the
  version in `images/agent/Containerfile` is another than the one that the first line of `config/golangci.yaml` names, and
  a newer version is taken in both in the same pull request. The build fails when the downloaded file has another SHA-256; its base is the image that `internal/patch` uses. The image is built on x86_64
  only: on any other machine the build stops at `jq` or `temporal`. Temporal's version and SHA-256 are those of the job
  `build` in `.github/workflows/ci.yaml`; a newer version is taken in `images/agent/` and in ci in the same pull
  request, and a Go test fails when they differ. Go never
  downloads another toolchain there (`GOTOOLCHAIN=local`). There is no C compiler, so no cgo and no
  `go test -race`.
  It also holds OpenSpec, as the command `openspec`, which runs as `scripts/openspec.sh` runs it in ci: the same Deno,
  checked against its SHA-256 (`DENO_VERSION` and `DENO_SHA256` in `images/agent/Containerfile`), and the packages that
  the copies of `deno.json` and `deno.lock` in `images/agent/` pin by hash; no npm or npx, no install script, and no network
  at run time. The build fails on a download with another hash, and on another machine than x86_64. A newer Deno or OpenSpec
  is taken in `images/agent/` and in `scripts/openspec.sh` or `config/openspec/` together, in the same pull request: a Go
  test (`internal/container`) fails and names the files that differ when one is forgotten.
- **Image for Rust:** `images/agent/Containerfile` has a second target, `rust`, beside the last stage, which is the image
  for Go (the workflow builds without naming a target, so Go's stays last, and work in Go downloads none of Rust). It is
  built on `buildpack-deps:trixie`, pinned by digest, which has git, `gcc`, the C library and `xz`. It holds Rust 1.100.0
  with Cargo, `clippy` and `rustfmt`, taken from Rust's own archive (`RUST_URL`, checked against the SHA-256 in
  `RUST_SHA256`, x86_64 only, installed by its `install.sh` into `/usr/local/rust`, whose `bin` is on the `PATH`). There is
  no `rustup`: it would download other tools, or another Rust, outside what is pinned, so a `rust-toolchain.toml` is
  ignored. Claude Code, `openspec` and `jq` are copied from the same stages as in the image for Go, and the user is the same.
  Cargo has no network (`CARGO_NET_OFFLINE=true`) and takes crates.io's packages from the workspace's folder `vendor/`,
  as `/.cargo/config.toml` in the image says (Cargo finds it from any folder; `/home/agent` is empty at each start and
  can't hold it). It puts what it builds in `/home/agent/target` (`CARGO_TARGET_DIR`), never in the workspace. Cargo writes
  `Cargo.lock` anew when it is missing or isn't what Cargo itself would write, and fails where the agent can't write the
  workspace's root; a package in `vendor/<name>/` needs a `.cargo-checksum.json` with the `checksum` of `Cargo.lock`.
  It is published as `ghcr.io/tunnel49/loom/agent-rust`, with the same provenance, and pinned in
  `config/sandbox/agent-image-rust`. The sandbox `rust` (the bullet below) names it.
  The target for WebAssembly isn't in the image. The tests of the image build it and need a network, Podman and gVisor.
- **Go modules:** there is no network, so prepare runs `go mod vendor` in its checkout of the commit, in
  the folder of every `go.mod` the definition opens (the root's, and `build/go.mod` when it opens that),
  and packs each `vendor/` folder with the rest (`internal/prepare`). Go checks each module against the
  `go.sum` beside it and uses that folder by itself. The definition opens `/vendor/` and `/build/vendor/`
  for reading, never for change: `/build/*.go`, `/build/cmd/` and `/build/testdata/` open the code and test data in `build/` and leave
  its dependencies closed. A step that opens one `go.mod` downloads nothing for the other. If a module
  can't be had, the job fails and its error names the folder besides Go's own message. The modules come
  from `proxy.golang.org`, never from a module's own server, and an agent can't add a module.
- **The sandbox `rust`:** the build workflow `rust` in `config/build-workflows.yaml` takes the Tasks that say `rust` under
  `## Code`, and runs `implement` and `fix` with `config/sandbox/implement-rust.yaml` and `fix-rust.yaml`. Both name
  `image: agent-image-rust` and `packages: cargo`, and have the instructions, the rule for the task list and the answers of
  `implement.yaml` and `fix.yaml`, but for the sentence on Go's tests: `implement-rust.yaml` has no `test-folders`, so the agent
  runs `cargo test` itself, and nothing runs the Rust tests by itself when it says that it is done. The agent can change what is
  under `crates/`, `dialekt/` and `tests/`, `README.md`, `release/version` and the Markdown pages directly in `docs/`, and read
  `FACTORY.md`, `Cargo.toml`, `Cargo.lock`, `rust-toolchain.toml` and `rustfmt.toml` in the root, `.cargo/`, `vendor/`,
  `openspec/specs/` and `.github/`; every other file is left out. A `Cargo.toml` in a crate is the crate's, so it can be
  changed; the root's can't.
- **Rust packages:** a definition with `packages: cargo` gets the packages of crates.io that the `Cargo.lock` in the root names,
  in `vendor/`, and without it prepare hands on Go's modules as before: Go and Cargo both fill `vendor/` in the root and each
  removes what the other put there, so a definition gets one kind. A repository can hold both. The prepare job runs outside the
  sandbox, with the Cargo of GitHub's runner, as `cargo vendor --locked --manifest-path <commit>/Cargo.toml <commit>/vendor`,
  started in an empty folder outside the commit with `RUSTUP_TOOLCHAIN=stable`, so that the commit's `.cargo/config.toml` and
  `rust-toolchain.toml` decide neither where the packages come from nor what runs. Cargo checks each package against its hash in
  `Cargo.lock`. What the commit has at `vendor` (a link too: the link itself is removed, not what it points to) is removed
  first, and is no part of what is handed on. What stops the job, each with a message in its log and nothing uploaded:
  - a source in `Cargo.lock` other than crates.io (`registry+https://github.com/rust-lang/crates.io-index`), a git address
    among them. The job reads `Cargo.lock` itself before it starts Cargo, since loom has no module for TOML, and lets through
    only the kinds of lines that Cargo writes: a line of any other kind stops it, with the line and its number, because TOML has
    other ways to write the same source;
  - Cargo's own refusal: a hash that isn't the one in `Cargo.lock`, a package that can't be downloaded, a `Cargo.lock` that
    doesn't fit the `Cargo.toml` files (`--locked`);
  - a file named like a secret (`*.pem`, `.env` and the rest, see Files) in a package: the workspace never holds one, and Cargo
    checks every file, so the package would fail in the agent's hands without a reason. The log names the file with its path
    under `vendor/`. The commit's own such files are left out as before.

  A repository that needs no package gets no `vendor/`. The reviews and `propose` get no Rust packages: their image has no Rust.
  **A new package, a new crate, or a crate that begins to use another crate of the repository,** is added by a person first:
  `Cargo.lock` lists the repository's own crates and what each needs, and the agent can't change it. The tests of this use a
  stand-in for Cargo and never reach crates.io; a `Cargo.lock` in another folder than the root isn't read.
- **Scratch:** `/scratch` is mounted only when the definition names a scratch volume (see
  Files).
- **Limits:** CPU, memory and process count on the container; the scratch volume, when there is
  one, on a file system of its own size; a wall-clock timeout on the job; `--max-turns` on the
  agent (120 turns). Filling the VM's disk only fails the agent's own run.
- **Permission mode:** `--dangerously-skip-permissions`, which Anthropic allows inside a container
  or VM as a non-root user: the boundary, not prompts, keeps the agent in.
- **Instructions:** the `instructions` in the step's definition, as Claude Code's prompt. prepare
  refuses a definition without them.
- **Prompt:** `config/sandbox/prompt.md` on loom's `main`, the same for every step whose result is a patch, and
  `prompt-findings.md` beside it for one that reviews and `prompt-answer.md` for one that answers and `prompt-tasks.md` for one that splits a Story, in place of Claude
  Code's built-in system prompt; its git and pull request instructions are off too
  (`CLAUDE_CODE_DISABLE_GIT_INSTRUCTIONS`). It says what any step's result must be and what the agent
  can't know otherwise. Leave out what the sandbox enforces, what one step needs (its `instructions`)
  and what is true of one repo (its `FACTORY.md`).
- **About the repo:** the text of its `FACTORY.md`, which act puts in the prompt after the step's
  instructions when the definition opens that file. A repo without one doesn't stop the step; the log says so.
  No `CLAUDE.md` is loaded, at the root or in a folder (`CLAUDE_CODE_DISABLE_CLAUDE_MDS`): it is for work
  outside the factory ([ADR 0024](decisions/0024-factory-agents-get-factory-md/adr.md)).
- **Tools:** Claude Code's Bash, Edit, Read and Write; Bash and Read for a step that reviews, answers or splits a Story. Its others start other agents, plan later runs
  or need the web. The log gets each thing the agent does, as a line of JSON.
  When Claude Code has ended, a notice on the run page gives its turns, time, tokens and cost at list price, and if it
  failed, the job's error gives its reason. The figures come from the last line of its output (`internal/act`).
  A notice of its own says how much of the subscription's 5-hour and weekly limits is used, and when each resets (UTC),
  as the last `rate_limit_event` line of its output gives them, also when it failed. When there is none, the log says so.
  A command that passes its time limit is stopped (`CLAUDE_CODE_DISABLE_BACKGROUND_TASKS`); otherwise
  Claude Code moves it to the background and waits for it, up to 10 minutes, before it exits.
- **The tests run by themselves:** a definition can name folders in `test-folders`, as `["/", "/build/"]`. When the agent says
  that it is done, and only then, `go test -timeout 5m ./...` runs in each of them that has a `go.mod`; the others are passed
  over without a word. It runs only if a file has changed (Bash included: a hook compares the files) since the last run or,
  before the first, since the agent started; what the tests leave behind doesn't count. When all pass, the agent ends and is
  told nothing. When some fail, or the code doesn't build, it gets the names of what fails and then the output, in at most
  8,000 characters with a note when the rest is left out, and is asked for its whole report again, with what still fails: only
  its last message becomes the report. It can go on or say again that it is done; without a changed file it then ends as if
  nothing had failed. Nothing else limits how often the tests run. A test that hangs is stopped after 5 minutes (the limit
  holds for a whole package) and named. Ci still tests the pull request. The log of the act job has a line for each run, also
  when all passed: `testhook: the Go tests passed in …`, or the names of the failing tests and packages (Claude Code is run with
  `--include-hook-events`, which puts the hook's standard error in its output). The agent doesn't get that line. What the agent
  does get, the tests' output included, is in the log as well, as the result of every command it runs is.
  The hook is `cmd/testhook`: the act job builds it on the runner (static, `CGO_ENABLED=0`) and mounts it read-only in the
  container, and passes it to Claude Code with `--settings` (`SessionStart` and `Stop`, the latter with a `timeout` of 900
  seconds). It always tests `/workspace`, wherever the agent's `cd` has gone, and only checks: it changes no file of the
  repository. Only `implement` names folders, the root and `build/`; with none named, nothing runs.
  The log's line for a run names every folder with a `go.mod` that the run covered: the folders whose tests all passed
  (`passed in …`), for each that failed the tests, the packages that failed and those of them that didn't build, or just that
  the tests failed when `go test` names neither, and a folder that has no tests (`no tests in …`, not "passed").
  **The result goes on to the reviewers.** After its other lines the hook writes one more, `testhook-result: ` and the run as JSON
  (`internal/testhook`, `result.go`), in the same call. Standard error is the hook's only way out of the container. The act job takes
  the last result from what Claude Code reports of the hook: the lines of the type `system` and the subtype `hook_response` for the
  event `Stop`, not what a command printed or the agent said, and not `hook_progress`. A call that ran no tests has an empty
  `stderr`, and the run before it stays the last. A call whose outcome isn't `success`, such as `cancelled` at the time limit,
  leaves no result, also when an earlier run had one. The act job wraps the key for it before the agent starts, as for the report,
  since the sign-in to Google Cloud may run out, and hands it on encrypted as `tests.sealed`. When finalize pushes the commit of
  `implement`, it writes the result after the title, with the ID of the commit's git tree (known before the commit is made) and
  whether it archived the Change after the run: lines `Tests-Tree`, `Tests-Archived` and `Tests-Folder`. Names are written with
  everything but letters, digits and `_` as `%XX`, so that no name of a test can be a reference, mention or address that GitHub acts on.
  A folder without tests isn't written, and when none had tests, or the result can't be read (the finalize log says so), the message is
  the title alone. No other step's commit has a result. The prepare job of a review reads it from the commit it has checked out, if
  the message names that commit's own tree, so a commit changed under the same message, a later commit and a commit on `main` have none
  (a message that names the tree and can't be read is logged, and the review goes on). The three reviewers are then told, after
  the instructions and `FACTORY.md` and before the Change or issue (it is put first in `issue.md`): that all Go tests passed in the
  folders that had tests, or for each folder what passed and which tests and packages failed and didn't build; that the tests ran in
  the building agent's sandbox, where tests that lack something skip themselves; and, when finalize archived the Change, that it
  changed `openspec/specs/` and `openspec/changes/archive/` after the run. Their instructions and prompt are unchanged. Anyone who can push to
  the branch could write such a message by hand; ci still decides.
  **Lines and findings:** in a repository with a `config/golangci.yaml` (today loom alone; in every other the tests run as
  before) the hook does more with the same run. At the start it keeps a copy of the files outside the repository (`/tmp`;
  `vendor/` is a link). The tests run with `-coverpkg=./...`, as in ci, and in JSON, which is how `go test` tells which tests
  skipped themselves; the agent is told of failing tests as it was, with none of what `-v` prints. For each folder whose tests
  all passed, the hook gives the profile and the diff of the Go files against the copy to the code of `cmd/untested-lines`, and
  the agent is told what that writes, word for word: each changed line that no test runs. When some of the folder's tests
  skipped themselves, it is also told which, with their packages and reasons, that ci has gVisor and Podman, and that a line
  that one of them runs needs no other test when it is named in the report. Then golangci-lint runs in the folder with
  `config/golangci.yaml` (never `--fix`, at most 2 minutes, and none starts or runs on once the hook has been at work for 840 seconds, so that the failing tests are still told; the log then says that the linters gave no result), and the agent is told each finding that the files of the start
  didn't have: the same file, linter and text count as the same finding, wherever its line is. What the agent is told is at most
  8,000 characters, failing tests first, then lines, then findings, and says when something is left out; the agent is asked for
  its whole report again, with what is left and why. It can put it right or say again that it is done, and then ends if it
  changed no file: ci holds the merge. When the lines can't be looked up (`untested-lines` fails for another reason) the agent is
  told that reason; when golangci-lint is missing, fails or is stopped, only the log says so, and the agent is told the rest.
  The log has a line of its own for each run and folder, after the line on the tests: how many changed lines no test ran and how
  many new findings, or that one of them couldn't be looked up and why. The agent doesn't get it.
- **Environment:** no secrets. The model credential stays with the model proxy.
  A test in `internal/act` (`credentials_test.go`) checks it from inside the container, in the containers for real: with the
  act job's `CLAUDE_CODE_OAUTH_TOKEN`, `GH_TOKEN`, `PACKAGES_READ_TOKEN`, `GOOGLE_TOKEN`, `ACTIONS_ID_TOKEN_REQUEST_TOKEN` and
  `ACTIONS_ID_TOKEN_REQUEST_URL` (made up) in the environment of the process that starts Podman, the agent runs a program that
  searches every process's environment, its home folder and every other file it can read, and the test fails when it finds
  one. Two more runs let each of the six into the container, in its environment and in files, and have to find each, so
  the search is shown to fail when it should. A token that the act job gets later has to be added to the list `sought` in
  that test.

### Files: permissions and policy

Two separate systems, each configured on its own in the definition. Neither is derived from the
other.

```yaml
permissions:              # file ownership, set by the trusted step before the agent starts
  readable: ["/README.md", "/go.mod", "/internal/", "/openspec/specs/"]
  writable: ["/internal/**/*_test.go"]
policy:                   # what the agent may change, told up front, enforced by a hook,
  allow: ["/internal/**/*_test.go"]  # validated by finalize
```

**Permissions.** The repository is not the unit the agent works on: it also holds support files
(`.github/`, `.devcontainer/`, build and tool configuration) that no step's agent needs. So the
agent's `/workspace` is a projection of the checkout: only the paths `readable` and `writable`
match, at their repository paths. Everything else is not there at all, not even its name. The
act job builds the projection as a copy (not as a mount per path), so a readable file is an ordinary file there; there is no chroot or namespace
inside the container. The two lists are read separately, each with its own `!`, and where both
match a file, `writable` wins. The managed settings keep the CLI from loading project settings,
hooks or MCP servers, since the agent can create such files in a folder it owns. Each file in
the projection has one of two states:

| State | How | The agent |
|---|---|---|
| hidden (the default) | left out of the projection | doesn't see it exists |
| `readable` | owned by `builder`, mode `644`, or `755` for an executable | reads it, can't change its content |
| `writable` | owned by `builder`, mode `664`, or `775` for an executable, in the `workspace` group, which is mapped into the agent's container and given to it (`--gidmap`, `--group-add`); its folder `775` where the definition opens it whole, and `1775` (sticky) where it opens only some files in it, but not writable for a file opened by its name | reads and changes it, and can add files beside it, but not beside one opened by its name |

The agent learns about builds only from what a step makes readable, from its own builds of that and
from `run-tests`' output.

A file that the definition opens by its name, such as `/README.md`, is opened alone. Its folder would be the
repository's root, and a program built there or a `git init` would get the whole patch rejected.

Nothing is handed over with `chown`, so building the workspace needs no root. A folder in which the definition
opens only some files, such as `docs/` for `/docs/*.md`, is sticky (`1775`), so the agent can delete or rename
only the files it added there, and none of the commit's. A folder that a `writable` pattern matches whole, such as
`internal/` for `/internal/`, at any depth, is mode `775`, not sticky, even when it holds only folders: the agent can
add, delete and rename files and folders there, and move them to another such folder. Claude Code's Edit and Write
save a file by renaming a new one over it where they can, so in such a folder the file they leave is a new one, owned
by the agent; elsewhere they write into the old one. finalize holds a deleted path to the policy as it does a changed
one. The act
job applies the states before the agent starts. A new file under the name of a hidden one arrives in the patch as a new file, which
applying refuses because the path exists; the step fails with a message that says so.

The agent builds and tests in its own container when its step opens everything that takes. When
the step hides part of what the build needs, it runs in a second container, `run-tests`: the
same image with a different command, as uid 64001, which owns nothing in it. Its `/workspace` is the full view, built afresh by the
trigger service for each call: a copy of the checkout with the agent's current files copied over
it (links copied as links, never followed), so no overlay sits on a layer the agent is changing.
So it builds the agent's current files with everything around them. A file the agent deleted still shows through from the checkout there;
the patch, not this view, is what counts.

```bash
podman run --rm --pull never --runtime "$RUNSC" --runtime-flag ignore-cgroups \
  --network none --runtime-flag network=none \
  --cap-drop ALL --security-opt no-new-privileges --read-only \
  --user 64001:64001 \
  --mount type=bind,src="$FULL_VIEW",dst=/workspace,ro \
  --tmpfs /tmp:rw,nosuid,size=1g --tmpfs /home/tests:rw,nosuid,size=500m \
  --env HOME=/home/tests --env TMPDIR=/tmp --env GOCACHE=/tmp/go-cache \
  agent-image@sha256:… run-tests
```

It sees the workspace read-only, writes only to its own `tmpfs` (gVisor overlays the rest), and
has no sockets and no network but a localhost of its own, so a test can start a local server.
`/tmp` allows exec, since builds run what they compile there. As for the agent,
CPU, memory and process limits wait for cgroup delegation (task 6.5). So the test code the agent wrote, which `run-tests` runs, can't change the
workspace, and nothing it writes (caches, coverage) reaches the patch. It is not secrecy: such a
test could deliberately print a hidden file, which keeps this a control against being steered by
sources the agent shouldn't see.

The agent triggers it from a hook through one socket, served by a small trigger service on the
host that reads nothing from the connection and starts a fixed command (a time limit comes with
task 6.5), so the
agent can only say "run the tests" and gets back only the output, Podman's messages included. It
answers one call at a time. Flooding the socket only slows
the agent's own run. `run-tests` having access the agent doesn't is the
point: permissions and policy govern the agent, not the stages around it. There is no `sudo` in the agent's container.

**Policy.** The `allow` patterns say which changes the step may make, whatever the permissions
happen to let through (a new file's name, for example):

1. **Told up front:** they are in the agent's starting context
   ([#208](https://github.com/tunnel49/loom/issues/208)).
2. **A hook while it works:** a `PreToolUse` hook in the root-owned managed settings refuses an
   Edit or Write the patterns don't allow, so the agent learns at once. A change made through
   Bash passes the hook; finalize still catches it.
3. **Finalize validates:** it rejects any changed path the patterns don't allow, and the
   other checks under [what crosses between jobs](#three-jobs-three-vms). This is the check that
   counts. It never filters: one violation rejects the whole patch and fails the step.

**Patterns** in both follow `.gitignore` semantics, `!` included. As in `.gitignore`, a pattern
without a slash matches at any depth, and a pattern that matches a folder covers everything in it:

| Entry | Means |
|---|---|
| `/README.md` | that one file at the root |
| `/docs/*.md` | the Markdown files directly in `docs/`, not those in its subfolders |
| `/internal/` | `internal/` and everything under it |
| `/internal/*`, `!/internal/*/` | the files directly in `internal/`, not its subfolders |
| `*_test.go` | Go tests anywhere |
| `*.go`, `!*_test.go` | Go code that isn't a test |

If a step's access can't be said in these patterns, that is a sign the repository's layout needs
fixing, not a reason to extend the pattern language.

**In the example,** the agent can read the listed files and nothing else, and `run-tests` builds
against the rest. It can change existing tests under `internal/`; writing into `internal/run/run.go`
gets `Permission denied`, and replacing it is caught by the policy. If it creates `internal/run/helper.go` beside a test, the hook refuses
it, and if it does so through Bash, finalize rejects the patch and the step fails.

**Nothing of the sandbox reaches the repository.** git stores a file's content, its type and one
permission bit, whether it is executable (`100644` or `100755`). Finalize applies the patch to its
own checkout, so the pushed files get their modes from git, never from the sandbox.

`/tmp` and the agent's home folder are `tmpfs` for the CLI's own state and for what the agent builds
(`go test`'s programs, Go's build cache); they are thrown away and never handed back. `/tmp` holds 1 GB and the home folder 2 GB (room for the
build cache of a large module's tests); both stay in memory. Both allow
exec, since Go runs programs from both. `noexec` there would stop nothing: the agent can run what it
puts in `/workspace`.

**Scratch volume.** A definition may add `scratch: <size>` (whole megabytes or gigabytes, as
`512M` or `4G`) for a step that needs room beyond `/tmp`: build output, caches, downloads through
a proxy. Setup makes a file system of that size (a loop-mounted image), empty,
mounted `nodev,nosuid`, its root folder in the `workspace` group with mode
`2770`, so the agent writes there and the job's other users can't. It is bound at `/scratch` in
the agent's container only, not in `run-tests`' and not in the patch step's, so nothing on it
reaches the patch, and it is thrown away with the job. Filling it fails only its own writes. With
no `scratch` entry there is no `/scratch` at all.

### Network: only proxies, only on localhost

This is Anthropic's **Unix socket architecture**. The agent's container has `--network none`: a
loopback interface and nothing else, so a DNS lookup or a connection to any other host fails.
The loopback is gVisor's own (`--runtime-flag network=none`; with Podman's setting alone there is
no usable one), so the host's localhost can't be reached through it. The tests' container has the
same.

Each proxy runs **outside** the agent's container, in the act job, as its own container under its own user, and listens on a
Unix socket. Each socket file is mounted into the container on its own (never a directory), and the
act job checks before `podman run` that exactly the expected sockets are mounted. Claude Code
sends its model requests straight to the model proxy's socket (see below).
For a tool that only takes a URL, a small relay inside the container listens on IPv4 loopback and
passes each connection to its socket: one address per proxy from `127.0.0.0/8` (`127.0.0.2`,
`127.0.0.3`, ...), each on its service's usual port. (IPv6 loopback is the single address `::1`.)
The agent sees only loopback addresses; each one leads to exactly one proxy, which decides what
goes further.

**Names.** The loopback addresses get names through a read-only `/etc/hosts` mounted into the
container, using our own names (`model.gateway`, `github.gateway`, ...); there is no DNS resolver,
so any other name fails to resolve. If a tool insists on a real hostname (`api.github.com`), the
same file can map it to the proxy's address, with a trade-off: the tool then speaks TLS to the
proxy, which must either terminate TLS with a certificate from a CA we install in the image (and
so can inspect and inject) or pass the tunnel through untouched (and so can only allow or deny by
name). Our own names over plain HTTP to the relay avoid that; a real hostname is an opening the
definition names.

Why a socket and not a shared network: containers that share a network namespace (a pod, or
Docker's `network_mode: container:`) share its egress too, so the agent would have the proxy's
internet access. A Unix socket crosses the boundary as a file, not as a network.

gVisor needs one setting for this: `runsc` connects to host Unix sockets only when started with
`--host-uds=open` (never `create` or `all`). That lets the sandbox connect to any socket it can see
through a mount, which is why only the named socket files are mounted, and it is set only when
the agent is given a socket. Inside, a mounted socket's owner shows as nobody, so the agent can
connect only to a socket anyone may write (mode `666`); the folder holding it on the host keeps
others there out. The `run-tests` trigger socket works this way on hosted runners (task 2.8a);
the proxies' sockets come with them. If host sockets can't be
used, the fallback is an `--internal` Podman network holding only the agent and the proxies, with DNS
turned off and each proxy bound to that network only, never `0.0.0.0`.

### The model proxy

Anthropic's **proxy pattern**: the credential lives outside the boundary and the proxy injects it.
Claude Code is pointed at its socket with three variables, none of them a secret:

| Variable | Value | Why |
|---|---|---|
| `ANTHROPIC_UNIX_SOCKET` | `/run/proxy/model.sock` | Its requests go to this socket |
| `ANTHROPIC_BASE_URL` | `http://model.gateway` | In plain HTTP, so the proxy can read them (no TLS tunnel, so no domain fronting); alone, the socket gets TLS. The name is never looked up |
| `CLAUDE_CODE_OAUTH_TOKEN` | a placeholder | Without a login it sends nothing. The proxy replaces it |

Tried with the pinned Claude Code (2.1.352) in a container under gVisor, through the real proxy to
a stand-in for Anthropic; each run of the act job tries it with the real one. The environment variable reference doesn't list the first one (the
[errors page](https://code.claude.com/docs/en/errors#remote-control-requires-the-anthropic-api)
does), so an upgrade could drop it; the fallback is the loopback relay with
`ANTHROPIC_BASE_URL=http://127.0.0.2`, as Anthropic's guide shows.

**Standard parts first.** Following Anthropic's secure deployment guide, the proxy is
[Envoy](https://www.envoyproxy.io/) with its
[`credential_injector`](https://envoyproxy.io/docs/envoy/latest/configuration/http/http_filters/credential_injector_filter)
filter, not a program of ours. The credential is the subscription's OAuth token
(`CLAUDE_CODE_OAUTH_TOKEN`, ADR 0003), which Envoy reads from a file only it can read and sends
as `Authorization: Bearer …`, only to a server whose certificate is for `api.anthropic.com`.

For the reviewers it can be another one, which the plan's monthly API credits pay for ([record
0045](decisions/0045-provisional-reviewers-use-the-api-credits/adr.md)): `cmd/api-credits` exchanges GitHub's token of the
job act for one of Claude's API, and asks with a request of one token whether the credits can pay. If not, the
subscription's token is used, and the run page says why. Claude's token lasts [twice as long as GitHub's has
left](https://platform.claude.com/docs/en/manage-claude/workload-identity-federation#token-lifetime-and-refresh), which is
ten minutes, and nothing renews it. So reviews in loom, which often take longer, stay on the subscription. It is on when the
settings on the branch `environment` have `CLAUDE_FEDERATION_RULE`, `CLAUDE_ORGANIZATION` and `CLAUDE_WORKSPACE`, and off without the first.

Built so far (`internal/modelproxy`): Envoy's official image, pinned by digest, with the credential
and the two endpoints below. It runs in plain rootless Podman, not under gVisor: it is trusted
code, needs the network and makes a socket on the host. Its container has no capabilities, a
read-only file system, a user of its own and one folder, the socket's. The token gets there as a
Podman secret, removed once Envoy runs. A Lua filter in Envoy (`filter.lua`) checks each request
as described below. The act job starts it for as long as the step's command runs, and gives the
agent's container its socket and the variables.

Inside the image, a root-owned managed settings file
(`/etc/claude-code/managed-settings.json`) denies `WebSearch` and `WebFetch`, so the CLI never
asks for them.

**What needs a check of ours.** Some request fields make Anthropic's servers reach out on
the agent's behalf, and with a subscription token there is no Console switch to turn them off
(that switch exists only for API keys). The managed settings stop the CLI from using them, but not
a raw request to the socket. So the filter forwards only what the pinned CLI sends (checked with
2.1.352), none of which reaches out:

| In a request | Forwarded | So this is refused |
|---|---|---|
| A tool | one with no `type`: a client tool, run by the CLI inside the sandbox | web search, web fetch, code execution, an MCP toolset and any other tool that Anthropic defines: each has a `type` |
| An image or document in the messages | a `source` of type `base64`, which carries the data | a URL that Anthropic would fetch, also inside a tool result or another document |
| An `anthropic-beta` value | the thirteen that the CLI sends | any other feature, such as the MCP connector (`mcp_servers`), which needs a value of its own |

A refusal is a 403 that says why, which the CLI shows the agent, and a line in the proxy's log. A
request is held until all of it is checked, up to Anthropic's limit of 32 MB; one whose body isn't
uncompressed JSON is refused. A new CLI version may send a new beta value: the pull request that
pins the version adds it to the list in `filter.lua`.

Only `POST /v1/messages` and `POST /v1/messages/count_tokens` are forwarded at all. Envoy
also drops any `authorization`, `x-api-key` or cookie header the agent sends, before adding the
token. Each rule gets a test that sends the rejected form through the real Envoy.

The filter reads the body and passes it on as it came. Rewriting every body in a service of our
own, against requests built so that Anthropic reads them differently than the filter does, is more
than this needs.

**Usage.** The subscription has no spend cap to set; its own usage limits apply. A run is bounded
by the step's time limit and `--max-turns`; spending more only hurts the agent's own run, which is
out of scope (see Logs). There is no model list, `max_tokens` ceiling, rate limit or request cap
in the proxy.

The agent also gets `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1` and `DISABLE_AUTOUPDATER=1`, as
Anthropic's dev container sets.

Other services follow Anthropic's **custom tools** pattern: one more proxy (or an MCP server
whose authenticated requests happen outside), one more socket, its own allow-list, added only to
the steps whose definition names it. A read-only GitHub API for one repository is an example.

### Logs

The agent's output, `run-tests`' output and the proxy's access log go to the job log, wrapped in
`::stop-commands::<random>` so no line can act as a workflow command, and the log stays usable for
troubleshooting. So do the messages of the container that makes the patch, which can name files the
agent made. Built so far: the agent's container, the patch's and the model proxy (`internal/act`). A step that read anything non-public (below) sends them only to encrypted
artifacts instead, since logs of a public repository are public.

**Non-public reads.** A definition that opens anything non-public (a private repository, a
non-public proxy) may only target a repository at least as private; otherwise it is rejected
before any job runs, since whatever the agent writes is published by the push. Proxies, like every other pipeline component, are part of the trusted base.

**Out of scope:** the agent harming only its own run (filling its disk, flooding its own sockets,
spending its run's model use, killing its own processes). It has many ways to fail its run; the design keeps it from affecting
anything else.

## Checks: what the result must show

Permissions and policy are about *where* the agent may change things. Many steps also need rules
about *what* the change does, which no path pattern can say. A test refactor is the clearest
case: its paths are easy (tests only), but it is valid only if the tests still check the same
behaviour, none weakened and none dropped. So a definition has a third part, `checks`, beside
the other two and configured on its own: the same kind of step in the pipeline as the policy
(validated before the push, one failure rejects the whole patch), but a different type of rule.

**Facts and rules.** A check is a rule over **facts** about the tree before the step (the commit)
and after it (the commit with the patch applied). Expressiveness lives in both halves:

- **Facts** are gathered by **collectors**: trusted code in loom's `main`, each named, versioned
  and reviewed like a proxy, each with a documented output and a unit test per field. A
  definition names the collectors it needs and their parameters. Adding what a check can see
  means adding a collector, not loosening anything.
- **Rules** are expressions over those facts, written in the definition with a message each, in
  [CEL](https://cel.dev/) (with its `sets` extension): no side effects, a bounded cost, facts as
  JSON, and strong enough for comparisons, set operations and "for every ... there is ...", so a
  new kind of check is usually a new rule, not new code.

| Collector | Facts, for `before` and `after` | Runs code from the tree? |
|---|---|---|
| `lines` | the lines of the changed files that the parameter `of` matches (patterns as in `policy.allow`), as path to list of lines, for `before` and `after`; an added file is only in `after`, a deleted one only in `before`; read from git, so a link is its target's text | no |
| `paths` | changed, added and deleted paths with modes; what the policy checks | no |
| `tests` | every test by name, with its result; whether the build passed | yes |
| `scenarios` | which spec scenario each test names (`openspec/specs/`), and which scenarios have none | no |
| `coverage` | lines and branches each test reaches | yes |
| `mutants` | for mutants of the files a parameter names, made by a pinned mutation tool from the `before` tree: which tests fail on each (it is *killed*) and which survive | yes |
| `diff` | per file, whether only formatting, names or order changed | no |

**What is built.** Only the collector `lines` and the rules over it are (spec `step-checks`, `internal/checks`,
`internal/definition`, `internal/finalize`). Rules have CEL's standard functions and `ext.Strings`, `ext.Sets` and
`ext.TwoVarComprehensions`, and finalize runs them after the policy. The other collectors in the table, and the verify
job that runs the ones that need code, are design only. In a definition `lines` looks like this, a rule that lets
a box be ticked and nothing else:

```yaml
checks:
  collect:
    lines: {of: ["/openspec/changes/*/tasks.md"]}
  rules:
    - rule: >-
        before.lines.all(path, old, path in after.lines && after.lines[path].size() == old.size()
        && old.all(i, line, after.lines[path][i] in [line, line.replace("- [ ] ", "- [x] ", 1)]))
        && after.lines.all(path, path in before.lines)
      message: in a task list, only ticking a box is allowed
```

The policy's own checks (above) are fixed and run on every step; `checks` adds to them and can't
turn any of them off.

**Example: refactor the tests.** The step may change only tests, and must show that they still
check what they checked:

```yaml
permissions:
  readable: ["/internal/", "/openspec/specs/"]
  writable: ["/internal/**/*_test.go"]
policy:
  allow: ["/internal/**/*_test.go"]
checks:
  collect:
    tests: {}
    scenarios: {}
    coverage: {}
    mutants: {of: ["/internal/**/*.go", "!*_test.go"]}
  rules:
    - rule: after.tests.build && after.tests.failed.size() == 0
      message: the refactored tests don't all pass on the unchanged code
    - rule: before.scenarios.covered.all(s, s in after.scenarios.covered)
      message: a spec scenario lost its last test
    - rule: before.mutants.killed.all(m, m in after.mutants.killed)
      message: a mutant the old tests caught now survives
    - rule: sets.contains(after.coverage.lines, before.coverage.lines)
      message: the tests reach fewer lines than before
```

So the step passes when the new tests pass, every scenario that had a test still has one, every
mutant the old tests killed is still killed, and no line lost its coverage. The mutants are the
strongest of these: a dropped or weakened assertion shows up as a mutant that now survives.

**Other steps say their own rules the same way,** for example:

| Step | Its checks, as outcomes |
|---|---|
| Write the behaviour tests | each new test names a scenario of the change; each builds and fails on `after` (the commit plus the new tests: red); no existing test changes |
| Make it pass | the step's failing tests pass on `after`; every test that passed on `before` still passes; no test changes |
| Refactor the code | no test changes; the same tests pass and fail as on `before` |
| Refactor the tests | as in the example |

A refactor changes either the code or its tests, never both in one step: that is what lets the
unchanged half stand as the check on the other.

**Where checks run.** Rules are evaluated in finalize, over the facts, before it commits; every
rule that fails is listed with its message in the step's result (so a retry can be given the
reasons) and the step fails. A collector that runs no code from the tree runs in finalize. One
that does (`tests`, `coverage`, `mutants`) runs in a **verify** job between the act job and
finalize, on its own fresh VM: it checks out the commit itself, decrypts the patch and applies it in a throwaway
container as finalize does, runs finalize's policy checks (no code runs for them) and stops on
the first failure, then runs each collector against `before` and `after` in a container like
`run-tests` (gVisor, no network, no sockets, no model, the tree read-only, a time limit). Each
collector parses its tool's report inside that container; its only output is the facts, which
the verify job's own steps read as data and encrypt like every artifact.

Collectors in finalize run only after the policy's checks have passed, and read the tree's
content from git (the result's blobs), never through the file system, so even a link a
definition names is read as its target text and never followed.

**Where the facts come from, and how far they can be trusted.** The verify job runs the tests
itself, from the commit and the patch; it never takes results from the sandbox, and a report the
agent writes into the tree counts for nothing. Each step's agent writes only one half, the tests
or the code they test (see the table above); the other half comes from the commit, written by
another step in another sandbox. So a careless or lazy agent can't make the facts wrong: a weaker
test shows up as a mutant that now survives, broken code as a test that fails.

What remains is that the half the agent wrote runs in the same process as the code it is tested
against (Go builds a package's tests and code into one binary), where deliberately hostile code
could interfere with what the run reports: print fake results, change coverage counters, exit
early, or, from the test side, read the code it tests and fail whenever it differs from the
original, killing every mutant without checking any behaviour. That takes an agent writing code to
cheat, which checks don't claim to stop: the policy still decides what can be pushed, such tricks
are visible in the diff, and the PR is reviewed; a review step (a separate agent,
[#169](https://github.com/tunnel49/loom/issues/169)) can add its verdict as one more fact.
Collectors are trusted code between the run and the facts, and are where gathering gets harder to
fool as needed (for example, reading the runner's results through a channel the process under test
doesn't share, or checking the tests that ran against the test files in the tree); what each
collector does is its own design, documented and tested like a proxy.

**Tests for the POC,** each one failing the step: a named link to `/proc/self/environ` read by
a finalize collector as a link; a new file under a hidden file's name, refused at apply.

## Why the isolation can be complete

The boundary has exactly these ways in and out, and each is ours:

| Channel | Direction | Controlled by |
|---|---|---|
| The workspace | in | prepare: the commit's files, regular files only, no secret-bearing files; the agent's view holds only its readable and writable paths |
| The changes | out | permissions and the hook inside; a patch made in a throwaway container (links stay links); finalize's checks of the applied result |
| Each proxy socket | both | the proxy's allow-list |
| The `run-tests` trigger socket | both | the trigger service: no input read, a fixed command |
| `run-tests` itself | runs agent code | its own container: workspace read-only, no network, no sockets |
| The verify job's facts | out | collectors run the tree's code in containers like `run-tests`; finalize only evaluates rules over the facts |
| Exit code and logs | out | the act job; output wrapped, encrypted instead for a step that read anything non-public |

There is no network interface besides loopback, no credential and no token inside, and finalize
never runs what the agent wrote.

**Trust assumptions,** stated so they can be reviewed:

1. **gVisor and every host process the agent can talk to** (Envoy and its filter, the trigger
   service, the copy that builds `run-tests`' view, any other proxy) hold as the boundary, here
   and in the verify job, where the agent's tests run under gVisor too. Each of those parses bytes the agent chooses,
   outside gVisor, so each is pinned, kept patched, runs as its own user with nothing but its
   socket and its upstream, and a new proxy is reviewed as part of this boundary. If one fails, the agent is root
   on the VM and the model token is compromised (see [Inside the act job](#inside-the-act-job)).
2. **The GitHub-hosted VM** is fresh per job and isolated from other jobs; artifacts are passed
   intact.
3. **GitHub** enforces each job's `permissions:` and keeps secrets out of jobs that don't name them.
4. **Anthropic** receives what the agent reads, by design ("isolation does not change what is
   sent to the model"). It is trusted with the code, and with the model proxy's rules it
   fetches nothing on the CLI's behalf.
5. **Our trusted code** (setup steps pinned by SHA, the proxies, the patch step,
   finalize) does what it says. This is the code to review closest: the model proxy's rules, the
   git steps, the path validation and finalize's checks of the result each get a test per
   rejected form.
6. **Every job holds Actions runtime tokens**, whatever its `permissions:`. Hence finalize takes
   "what went in" from the commit, not an artifact.
7. **The boundary ends at the push.** Pushing publishes the branch, and opening the PR runs the
   repository's workflows on it. From there the repository's own workflows and agents must treat
   the branch as untrusted (next section).

What remains: whatever is in the diff is published when it is pushed, the agent's messages go
to the model, and what a proxy forwards reaches that proxy's upstream. Finalize writes the PR title, description and commit message from fixed templates and the
issue's title, with no text from the agent but the title, What and Why of a `propose` or a `record`, made harmless as above: the description becomes the commit message on `main`, where
a `Closes #N` counts even inside a code block.

## After the push: the rest of the factory

The sandbox ends at the push, so the jobs that run on the agent's branch afterwards need the same
care:

- **ci** on agent branches runs with `contents: read` and no secrets, so test code the agent
  wrote runs with nothing to steal. Its cache entries stay in the pull request's own scope as
  long as code from an agent branch never runs in a job on the default branch (no
  `workflow_run`, `workflow_dispatch` or scheduled job on `main` that runs a PR's code), and no
  trusted job reads ci's artifacts as anything but agent output.
- **Repository default** workflow permissions are read-only.
- **Finalize's push token** has no `workflows` permission, so `.github/workflows/` can't be pushed
  even if every other check slipped.
- **Secrets** live in environments restricted to `main`. No job of a step gets the Temporal key.
- **The workflows that react to the PR** (merge, audit, pr-title) treat it as untrusted.
- **Prompt sources:** the agent's task comes only from an issue that someone with Write in loom was
  the last to write, or, for a Task that has to be signed, from its signed copy: its title and text, not its comments, or the change it names in the step's commit. Beyond that, a proxy's allow-list decides
  who else can speak to the agent: a definition that opens third-party content (a package's README, public issue comments) says so
  by name, and a GitHub proxy is limited to operators' content where it can be.

## Where we follow Anthropic's guidance and where we differ

| Topic | Anthropic's guidance | This design | Why |
|---|---|---|---|
| Approach | Custom container, or a VM, for unattended runs | Custom container under gVisor, on a throwaway VM | gVisor rated "excellent (with correct setup)"; the VM adds a second boundary for free |
| Container flags | Hardened `podman run` | The same flags | |
| Network | `--network none` plus a Unix socket to a proxy outside | The same | |
| Egress firewall inside the container | Reference dev container's `init-firewall.sh`, with `NET_ADMIN` and `NET_RAW` | Not used | It needs capabilities inside the boundary; with no network at all there is nothing to filter. The guide says the firewall is optional when other network controls exist |
| Credentials | Proxy pattern, credential injected outside | The same, with Envoy's `credential_injector` and the subscription token; a short filter refuses server tools, MCP servers and URL sources | Closes the allowed host as a way out, where no Console switch applies |
| Code mount | Read-only, writable locations via `tmpfs` or a volume | The agent's workspace is a projection holding only its readable and writable paths, ownership makes each readable or writable; `run-tests` gets a fresh copy of the full checkout with the agent's current files copied over it; new names held to the definition by a hook and by finalize | The agent sees exactly what it may read and change; support files don't exist for it |
| Secret-bearing files | Exclude `.env`, keys and the like before mounting | prepare leaves those out of the workspace | |
| Inner Bash sandbox (bubblewrap) | Optional extra layer inside a container (`enableWeakerNestedSandbox`) | Left out on purpose | The whole container is the untrusted zone: no credential, no route out, nothing beyond its own workspace to protect. bubblewrap would only separate the Claude client from its own commands, which have the same trust; it would also need user namespaces inside gVisor. Anthropic itself calls the Bash sandbox "not a security boundary" on its own |
| sandbox-runtime | Lightweight option, beta | Not used as the boundary | Shares the host kernel; gVisor is stronger. |
| Output | Review changes before persisting (overlay) | The act job hands back a patch; finalize checks and applies it, never runs the output | Same idea, done in a separate trusted job |
| Cloud | Private subnet, firewall to the proxy only | Later: Cloud Run jobs with Direct VPC egress and a firewall allowing only the proxy or model API | Containers in one Cloud Run instance share a network, so the socket design needs a check there first |

## Left out on purpose

The per-step allow-list, the sandbox and review of the PR are the gate. A guard is added only
where one failure is enough to do harm; a threat that needs a faulty pipeline, a faulty
definition, a malicious agent and a reviewer who misses it, all at once, gets no code, and
nothing is guarded by a block list. On that ground these were dropped after the security
reviews had added them ([audit on #206](https://github.com/tunnel49/loom/issues/206#issuecomment-7823271222)):

- a model proxy service that parses, allow-lists and re-serialises every body (a short filter in
  Envoy stays), and a model list, `max_tokens` ceiling, rate limit and request cap;
- refusing what a reviewer might not see on GitHub (binaries, generated-file markers, invisible
  Unicode, colliding paths, rendering limits), and new links after a non-public read;
- refusing symlinks, submodules and executable bits the definition doesn't name;
- binding artifacts to their run, minting the OIDC token late, `env -i` for the proxies;
- keeping all agent output out of the job log, and banning the Actions cache in runs with a
  act job;
- caps on the `run-tests` socket beyond a time limit, and a fixed-size workspace file system;
- `:` and `,` as malformed pattern characters (per-path mounts are gone).
- a test that pushing `.github/workflows/` is refused: no code of finalize's enforces it; the
  push token's missing `workflows` permission does, set in finalize's App manifest.

## Open points for the POC

- ~~`runsc --host-uds=open` on a hosted runner, or the internal-network fallback.~~ Answered: it works under rootless Podman on a hosted runner (task 2.8a, in ci), so no fallback.
- ~~`ANTHROPIC_UNIX_SOCKET` with the proxy, or the loopback relay.~~ Answered: the socket works, with a plain HTTP base URL and a placeholder token (see The model proxy).
- ~~Envoy with the subscription's real OAuth token.~~ Answered: it works (loom#351). ~~The beta headers the pinned CLI sends, and the filter.~~ Answered: see The model proxy.
- Later, to bound a gVisor escape: keep the model token off the VM, in a model proxy run by
  Tackler (Cloud Run), with the act job holding only a credential that expires with the run.
- CPU, memory and process limits under rootless Podman: `runsc` ran with `--ignore-cgroups` in
  the 2026-12-17 trial, so the limits need cgroup delegation to the runner user (a systemd user
  session) or another way.
- ~~Whether Claude Code's file tools work on a writable file, whose sticky folder refuses a new file
  renamed over it.~~ Answered: Edit and Write do (2.1.352, tested in `internal/act`).
- Which mutation tool per language, and a cap on mutants so a check fits the step's time limit.
