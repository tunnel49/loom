# Glossary

Terms used in Loom's design. For the factory on Temporal ([#145](https://github.com/tunnel49/loom/issues/145), theme [#204](https://github.com/tunnel49/loom/issues/204)) the design uses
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

## Loom's terms

- **Step**: one agent task in a change's workflow, for example "implement". The workflow starts it as
  an Actions run and reads the run until it has ended.
- **Sandbox definition**: one file per step in loom that says what the step's sandbox reads (what is
  checked out), which paths it may write, which access it gets (no Temporal key, no write token) and
  which instructions and limits it runs with. Temporal's Python SDK has an unrelated "workflow
  sandbox"; Loom's sandbox is the Actions job an agent runs in.
- **Act job**: the Actions job built from a sandbox definition, where the agent runs.
- **Finalize job**: the job after the act job, outside it, that checks the writes against the
  sandbox definition, pushes and opens the PR.
