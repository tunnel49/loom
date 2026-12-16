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
| Activity | One unit of work that can fail and be retried. Calls to the outside world, agents included, happen here | A **step**, for example "implement" |
| Asynchronous Activity Completion | An Activity returns without a result, and something outside completes it later by its ID | A step starts a sandbox job; the finalize job completes the Activity |
| Worker | A process that polls a Task Queue and runs workflow and activity code | A short GitHub Actions job that runs until there is nothing left to do |
| Task Queue | The queue Workers poll for work | One queue for the factory |
| Event History | The durable log of everything a Workflow Execution did, replayed to rebuild its state | Why a change survives a job ending at any point |
| Signal | A message sent into a running workflow, with no answer | A GitHub event, for example an approval or a comment |
| Query | A read of a workflow's state that changes nothing | "Where is this change?" |
| Update | A message that changes a workflow and gets an answer | Not used yet |
| Timer | A durable wait inside a workflow. The service fires it on time, but the workflow only moves on when a Worker picks up the next task | With Actions Workers, a scheduled sweep job runs a Worker so fired timers are handled |
| Child Workflow | A workflow started by another workflow | Not used yet |

## Loom's terms

- **Step**: Loom's word for an Activity in a change's workflow.
- **Sandbox definition**: one file per step in loom that says what the step's sandbox reads (what
  is checked out), which paths it may write, which access it gets (no Temporal key, no write
  token) and which instructions and limits it runs with. It is the Activity's input. Temporal's
  Python SDK has an unrelated "workflow sandbox"; Loom's sandbox is the Actions job an agent runs in.
- **Sandbox job**: the Actions job built from a sandbox definition, where the agent runs.
- **Finalize job**: the job after the sandbox job, outside it, that checks the writes against the
  sandbox definition, pushes, opens the PR and completes the Activity.
