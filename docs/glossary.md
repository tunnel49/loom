# Glossary

Terms used in Loom's design. For the factory on Temporal ([#145](https://github.com/tunnel49/loom/issues/145), Theme [#204](https://github.com/tunnel49/loom/issues/204)) the design uses
Temporal's own names; Loom's names come after them. Source for Temporal's terms:
[Temporal's glossary](https://docs.temporal.io/glossary).

## Temporal's terms

| Term | What it is | In Loom |
|---|---|---|
| Namespace | An isolated space for workflows, with its own access and retention | One namespace for the factory |
| Workflow (definition) | Code that describes a whole process. It must be deterministic | The process a change goes through, in Go, in loom |
| Workflow Execution | One running instance of a workflow, with a Workflow ID chosen by the starter | One change, for example one issue |
| Run | One attempt of a Workflow Execution; a retry, reset or continue-as-new starts a new run with the same Workflow ID | Rarely matters to Loom |
| Activity | One unit of work that can fail and be retried. Calls to the outside world, agents included, happen here | Starting a **step**'s Actions run, reading it until it has ended, or stopping it |
| Asynchronous Activity Completion | An Activity returns without a result, and something outside completes it later by its ID | Not used: the workflow reads the run from GitHub until it has ended ([ADR 0022](decisions/0022-temporal-runs-the-factory/adr.md)) |
| Worker | A process that polls a Task Queue and runs workflow and activity code | One GitHub Actions job that stays until the change is built |
| Task Queue | The queue Workers poll for work | One queue for the factory |
| Event History | The durable log of everything a Workflow Execution did, replayed to rebuild its state | Why a change survives a job ending at any point |
| Signal | A message sent into a running workflow, with no answer | A flow frees its repository's lock with one when it is done. (A GitHub event, for example an approval or a comment, is planned.) |
| Query | A read of a workflow's state that changes nothing | "Where is this change?" |
| Update | A message that changes a workflow and gets an answer | Not used yet |
| Timer | A durable wait inside a workflow. The service fires it on time, but the workflow only moves on when a Worker picks up the next task | The pause between two reads of a run, and the time limit of a step |
| Child Workflow | A workflow started by another workflow | The lock that every flow but `discuss` holds: named after the repository, so that Temporal refuses a second one; it ends with its parent when the flow closes |

## Our own terms

Many of our terms are everyday words too, and some are also words of Temporal or OpenSpec. Those have a capital when they
mean ours, so that a reader, person or agent, can tell a Change from any change. The others have no second meaning here and
stay in lower case. Write a term as it stands in this list.

### With a capital
- **Theme**, **Capture** (a **Signal** or an **Idea**), **Proposal**, **Story** and **Task**: the types of our issues.
  [conventions.md](conventions.md#issues) says what each of them is.
- **Bug**: a kind of Story, for something that doesn't work as it was meant to.
- **Change**, **Refactoring**, **Docs**, **Design** and **Chore**: the kinds of a Task. A Change is the smallest viable
  change: it changes a Behaviour. A Refactoring changes the code, or only its tests, and no Behaviour. Docs changes
  documentation. A Design brings the page on how the repo works now up to date. A Chore is trivial, such as a spelling
  error or a version. The design of a Change has no capital.
- **Behaviour**: any characteristic of the software that a user of it can observe (measure) from outside.
- **Value**: what someone gets from a Story, the part after its "in order to". The value of a setting or a field has no
  capital.
- **Flow**: a Temporal workflow of the factory that runs Steps, such as `build` or `propose`.
- **Step**: one agent's work in a Flow, such as `implement` or `review`. The Flow starts it as an Actions run and reads the
  run until it has ended. A step in a scenario, a job or a list has no capital.
- **Plan** and **Apply**: the two runs of a workflow that changes settings. Plan shows what would change and writes nothing;
  Apply makes those changes. The plan is what Plan shows.

### In lower case
- **factory**: loom's Flows and Steps together, from an issue to a reviewed pull request.
- **operator**: someone with Admin or Maintain on the repo ([ADR 0007](decisions/0007-operators-role/adr.md)).
- **sandbox**: what an agent runs in, inside an Actions job. Temporal's Python SDK has an unrelated "workflow sandbox".
- **sandbox definition**: one file per Step in loom that says what the Step's sandbox reads (what is checked out), which
  paths it may write, which access it gets (no Temporal key, no write token) and which instructions and limits it runs with.
- **act job**: the Actions job built from a sandbox definition, where the agent runs.
- **finalize job**: the job after the act job, outside it, that checks the writes against the sandbox definition, pushes and
  opens the pull request.
- **reviewer**: a Step that reads a commit and hands back findings. A person who reviews is called a person.
- **finding**: one problem that a reviewer found.
- **patch**: the changes to files that a Step hands back, which the finalize job checks.
- **issue artifact**: what the work on a Task leaves on its issue beside the pull request: research, plans, findings.
- **behaviour case** and **golden case**: what an agent's instructions are tested on
  ([ADR 0032](decisions/0032-instructions-are-tested-on-cases/adr.md)). They are about how an
  agent behaves, not about the software's Behaviour.
- **decision record**: a choice and its reason, in `docs/decisions/`.
- Words of one repo, which it explains itself: **stage** in [Tackler](https://github.com/tunnel49/tackler/blob/main/FACTORY.md),
  **vocabulary** in [dialekt](https://github.com/tunnel49/dialekt/blob/main/FACTORY.md) and **audit** in
  [Temple](https://github.com/tunnel49/temple/blob/main/FACTORY.md).

## OpenSpec's terms

As OpenSpec writes them, in lower case: a **spec** says what the Behaviour is, in **requirements** with **scenarios**. An
OpenSpec Change is the folder in `openspec/changes/` that describes a Change: it has a **proposal**, a **design**, the specs
it changes and a list of **tasks**. So a proposal is a part of a Change, and
a Proposal is an issue; a task is a line in that list, and a Task is an issue.
