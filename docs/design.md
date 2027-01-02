# How Loom works

This is loom's design as it is on `main`. A pull request that changes the design updates this page. What is planned is in
the [issues](https://github.com/tunnel49/loom/issues), each with its own design.

What the factory does, scenario by scenario, is in [`openspec/specs/`](../openspec/specs/). Why something was chosen is in
the [decision records](decisions/README.md). Words with a capital are in the [glossary](glossary.md).

## The parts

Loom is a factory: a Story goes in, and reviewed pull requests come out. Agents do the writing, and people decide.

- **GitHub** is the record. Issues say what is wanted, pull requests what was done, and every job runs in GitHub Actions.
- **A Flow** is a Temporal workflow that takes one issue through one piece of the way, such as writing its design or
  building it. The Flows are the Go module in `build/`. Temporal Cloud remembers how far each one is.
- **A Step** is one agent's work in a Flow. It runs in the sandbox, a workflow of its own (`sandbox.yaml`). Its definition,
  `config/sandbox/<step>.yaml`, says what the agent is asked, which files it sees and which it may change. The code around
  the agent is in `internal/`.

The Flow starts the Steps, waits for them and writes to issues. An agent never starts anything.

The sandbox of a build's Step `implement` is decided by the build workflow (`config/build-workflows.yaml`) that the one who
starts the build names, as `WORKFLOW` in the job's environment. When none is named, `## Code` in the Task decides, as before.
The Step `fix` goes by `## Code` alone. See [sandbox.md](sandbox.md).

## From a Story to `main`

```mermaid
flowchart TD
    story(["Story"]) -- "form" --> split["split<br/>files the Tasks"]
    split --> task(["Task"])
    task -- "loom:active" --> propose["propose<br/>writes the OpenSpec Change"]
    propose --> design{"A person approves<br/>the design"}
    design -- "merged" --> implement["implement<br/>builds the Change"]
    implement --> review["the reviewers<br/>comment what they find"]
    review --> code{"A person approves<br/>the code"}
    code -- "something is wrong: form" --> fix["fix<br/>adds a commit"]
    fix --> review
    code -- "merged" --> done(["On main, Task closed"])
```

1. **The Story is split.** The agent reads the Story and the repository, and the Flow files the Tasks that it hands back as
   sub-issues. It turns a Story down that has no real case, and says why on the issue.
2. **The Task gets its design.** Someone sets the label `loom:active` on a Task. An agent writes the OpenSpec Change that
   the Task names, and its pull request is where a person decides on it. A page that reads the design aloud is linked there.
3. **The Task is built.** The merge of that design starts the build. An agent gets the Change, writes code and tests, and
   once each task in it is ticked, its pull request also archives the Change and brings `openspec/specs/` up to date.
4. **The commit is reviewed.** Each reviewer is a Step with a question of its own, and all run at once. Their findings
   become a comment on the pull request, and each one that asks for something also a thread. In loom an open thread holds
   the merge.
5. **A person approves,** and the merge queue merges what ci passes. When something is wrong, the Flow `fix` has an agent go
   on with the same pull request, from the comments, the open threads and the checks that failed.

What people write on an active Task is answered there by an agent, at any time.

## The Flows

| Flow | What it does | Starts with |
|---|---|---|
| `split` | makes the Tasks of a Story | the form |
| `task` | finds out whether design or build is due for a Task, and does that | `loom:active`, or the merge of the Task's design |
| `propose` | has the design of a Task written | `task`, or the form |
| `build` | has a Task built and reviewed | `task`, or the form |
| `discuss` | answers the comments on a Task | a comment on an active Task |
| `fix` | has a factory pull request put right, and reviewed again | the form |
| `review` | has one commit reviewed | the form |
| `record` | has a decision written down as a decision record | the form |

The form is that of `build.yaml`. `start-task.yaml` fills it in when a label, a comment or a merge starts a Flow. In loom,
only Tasks that `split` filed get a design or a build, beside those of the authors in `config/task-authors.yaml` and those
filed before the date there. [factory-loop.md](factory-loop.md) has each Flow in detail.

**One Flow at a time works on a repository,** because two would change the same code. A lock in Temporal, named after the
repository, sees to that. Only `discuss` runs beside the others, since it changes no code.

**A Flow survives its job.** The code of a Flow runs in one GitHub Actions job, which stays until the Flow has ended. When
that job is lost, the next one for the repository goes on where the Flow was. A Step is started at most once, so
nothing is built twice. When an agent stops because Claude's limit is used up, `build` and `review` wait for the reset and
run that Step again.

## A Step

A Step is three jobs on fresh machines. The files that go from one to the next are encrypted:

| Job | What it does |
|---|---|
| prepare | packs the commit, the definition and the issue |
| act | runs the agent, and hands on what it made |
| finalize | checks that against the definition, and opens the pull request |

A definition says which of four things the agent hands back: a patch, findings, an answer or Tasks. finalize turns a patch
into a pull request, and findings into comments on one. The Flow writes the answer or the Tasks to GitHub.

**The agent is taken to be untrusted.** It is Claude Code in a container under gVisor, without a network. It finds only the
files that the definition opens. Its one way out is a proxy to the model, which holds the credential, so the agent never
does. That is the subscription's, or for the reviewers, once it is set up, one that the plan's monthly API credits pay for. A patch that touches anything else than the definition allows is refused whole. Nothing that the agent made runs
in finalize, the job that can push.

**It is told little:** the Step's instructions, the repository's `FACTORY.md`, and the issue or the Change that it names.
Some Steps also get the issue's discussion or its sub-issues. The definition says so.

[sandbox.md](sandbox.md) has the design of the sandbox, and each Step in detail.

## Whom the factory listens to

- **Starting work takes the role Write in loom.** An issue counts only when someone with Write was the last to write it, or
  when the factory filed it and nobody has changed it since. Comments by others are left out. A Step that needs a signed
  copy of its Task (`signed-builds`) is told the title, text and change of that copy and nothing of the issue's own, so
  there it doesn't matter who wrote the issue last.
- **Steps start only from a Flow.** Google Cloud holds the key that the jobs of a Step need, and refuses it to a run that
  a person started. The exception is `trial`, a small Step that runs when the sandbox's own code changes.
- **Everything runs from loom's `main`:** Flows, definitions, instructions and checks. So no pull request can change the
  rules that it is built by, and a mistake on `main` reaches every repository at once.
- **The factory's Apps have no key.** Each trusts one workflow file on `main`: `finalize.yaml` pushes and opens pull
  requests, `build.yaml` saves sessions, and `factory-merge.yaml` merges. No agent runs in any of them.
- **A Task's approval is signed.** Someone quotes the comment pinned to the Task, and `approve-task.yaml` signs a copy of
  its title, its text and its artifact `Change`, with who approved and their role. That artifact holds what the Task
  changes in the specifications. GitHub keeps it under the Task's address, such as
  `tunnel49/dialekt#93`. `.github/actions/signed-task` gives the newest copy that an admin or a maintainer approved, so a
  later edit of the Task changes nothing. dialekt's Tasks are signed so far.
- **No build without that signature.** `implement`, `fix` and the reviewers start only for a Task that has such a copy.
  A repository goes on without one only when its own `catalog-info.yaml` on `main` is a `Location` with its name and the label
  `tunnel49.net/unsigned-tasks: allowed`; everything else needs it, also a catalogue that can't be read. What an
  agent is told still comes from the Task as it is now.
- **The approved change is put in by the factory.** When the signed copy has a change, `prepare` puts it into the specifications
  with `dialekt put` before the agent starts, and `finalize` puts the same change in again on its own checkout, so the pull
  request brings the specifications as `dialekt put` writes them and nothing of them comes from the sandbox. It goes into the
  files of a commit on `main`: for `implement` the Step's own commit, for `fix` and a review the commit where the pull
  request left `main`. So a change is never put in twice, and the newest approval replaces an earlier one. `finalize` never asks
  for the signed copy: it puts in what `prepare` put in, checked by its SHA-256. The agents of `implement` and `fix` read all of
  `dialekt/` and change only a `README.md` there. A Task approved again while its pull request is open is reason enough for `fix`
  to run. Spec `approved-change`; details in [sandbox.md](sandbox.md#the-approved-change).
- **Merging takes a person's approval.** `factory-merge` can merge without one in the repositories on
  `config/factory-repositories.yaml`. That list is empty.

## Where it works

A Flow takes any public repository of the organization by its name, with these limits:

- `split` and `discuss` work on loom's issues only, and only loom's Tasks start from a label or a merge.
- Reviews are for loom, loom-e2e and dialekt, since the findings are public.
- `implement` and `fix` build Go. Their agent's image is made for Go, and they can't change workflows.

## What stays of a run

- **On the issue:** the agent's whole session, as an artifact.
- **On the pull request:** the agent's report, and what the reviewers found.
- **In Grafana:** a span for each Step and Flow, and once a day the scores of the project's principles (`cmd/pillars`).
- **In Temporal:** each Flow as a timeline, with links to its runs.

The repositories are public, and so are their logs. That is why the files between the jobs are encrypted, and why
nothing secret is printed.

## Settings and secrets

What belongs to one organization, such as the Google project, is in `settings.env` on the branch `environment`, and
no code is there. What other repositories use is on weave's branch `environment`, and a job takes it from there by
name. The keys for Temporal and Grafana are in Google Secret Manager. Claude's token is a secret of the GitHub
organization, and of a Step's jobs only act gets it. [setup.md](setup.md) has the Apps, the rules for branches and
how to set it all up.

## Around the factory

- **ci** tests every pull request to loom, and names each changed line of Go code that no test runs.
- **pr-title** holds pull requests to the [conventions](conventions.md). Other repositories call it from here.
- **intake** puts issues and pull requests on the Weave project, and sets the Status of a pull request there.
- **audit-dispatch** starts Temple's audit for pull requests in every repository with the topic `loom`.
- **repo-setup**, **repo-create** and **planning** set up repositories and the Weave project. Each shows a Plan, and
  waits for approval before its Apply. [Tackler](https://github.com/tunnel49/tackler) manages the organization itself.

## Merging without Temporal

`merge.yaml` merges an approved pull request from a branch `implement/…` once ci is green on it. GitHub's events start it,
without a Flow. Other repositories call it from loom. [agents.md](agents.md) says what it does, and [usage.md](usage.md) how
to call it.
