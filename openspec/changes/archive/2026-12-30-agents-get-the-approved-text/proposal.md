## Why

In a repository whose Tasks are signed, such as [dialekt](https://github.com/tunnel49/dialekt), nothing is built, corrected or reviewed before an
admin or a maintainer has approved the Task. But the agents are still told the issue as it is at that moment, so an edit after the approval
reaches them, and nobody has approved it. An edit can also stop a build for no reason: a box ticked by someone without Write in loom makes the next
Step refuse the Task. And the Task's change to the specifications, which is approved and signed with it, reaches no agent at all.

The job that prepares a Step already has the signed copy. Nothing reads it yet.

Task: [loom#1112](https://github.com/tunnel49/loom/issues/1112), part of [loom#1109](https://github.com/tunnel49/loom/issues/1109).

## What Changes

- For a Task that has to be signed, the agents of `implement`, `fix` and every reviewer are told the title, the text and the change from the signed
  copy, and nothing of the issue's own title and text. The pull request's title comes from there too.
- Who wrote such an issue last no longer matters.
- Without a signed copy, the Step stops and says so.
- Where no signature is needed, everything stays as it is.

## What an agent is told

For a signed Task this takes the place of the issue or its OpenSpec change. Title, text and change stand there exactly as in the copy:

```markdown
The Task to work on, tunnel49/dialekt#94, as it was approved:

# <title>

<text>

The Task's change to the specifications, as it was approved. It holds files, each with its path between backticks on a line of its own and a block below it. In a feature file, marks say what is new, replaced or gone. Any other file is given whole.

<change>
```

When the copy has no change, "The Task changes no specification." takes the place of the last two paragraphs.

What `fix` is told of the pull request, and `review-with-history` of the discussion, comes after that, chosen as today. Where the discussion says when
the Task was last written, it says for a signed Task: "The Task's title and text above are those that were approved."

## What the job gets

The workflow already has these values. A person hands them to `cmd/prepare` (see Impact), as environment variables:

| Name | Value |
|---|---|
| `SIGNATURE_NEEDED` | `true` or `false`: what `cmd/needs-signature` found for this Step and repository |
| `SIGNED_FILE` | the path of a file with the approved text |
| `SIGNED_CHANGE` | the path of a file with the approved change; empty when the copy has none |
| `SIGNED_TITLE` | the approved title |

The last three are empty when no signature is needed.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `signed-builds`
- `agent-sandbox`

## Limits to hold to

- `prepare` goes by `SIGNATURE_NEEDED` alone. It doesn't look up for itself which repositories need a signature, since that is about to be kept
  elsewhere.
- The instructions and prompts in `config/sandbox/` stay as they are: repositories without signed Tasks use the same ones.
- What an agent finds in its workspace and may change stays what its definition says. Nothing here writes the files of the approved change.
- The existing tests that run `prepare` get `SIGNATURE_NEEDED=false` in their environment, and what they assert stays.

## Impact

- `internal/prepare`, its tests and those of other packages that run it, and `docs/`.
- **By a person, before the pull request that builds this is merged:** these lines in `.github/workflows/sandbox.yaml`, in the `env` of the step
  `seal`. Until then nothing reads them. Without them every Step in every repository stops after the merge, and says why.

  ```yaml
  SIGNATURE_NEEDED: ${{ steps.signature.outputs.needed }}
  SIGNED_FILE: ${{ steps.signed.outputs.file }}
  SIGNED_CHANGE: ${{ steps.signed.outputs.change }}
  SIGNED_TITLE: ${{ steps.signed.outputs.title }}
  ```

- **By a person, with the merge:** the header of `sandbox.yaml` and the descriptions of the input `issue` there and in `build.yaml` say that someone with
  Write in loom has to be the last to write the issue. For a signed Task that is no longer so.
- **A dialekt Task that names an OpenSpec Change** is no longer built from it. Such a Task needs its change in the artifact `Change`, and a new approval,
  before its next Step.
- **After the merge, by hand:** have an approved dialekt Task reviewed after an edit, and compare what the log of the job `act` says that the agent is
  told with the approved text.

Not in this Change: bringing the files of the approved change into the pull request, and what the Flows read from the issue, such as the kind of code
under `## Code`.
