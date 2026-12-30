## Why

Which repositories are built without a signed approval stands in a list in loom, `config/unsigned-repositories.yaml`. Whoever runs one of them has
to change another repository to have its Tasks approved from now on, or to take that back, and nobody who works in it can see there what
holds. And when the list can't be read, every build stops, also that of a Task with a signed approval.

Task: [loom#1139](https://github.com/tunnel49/loom/issues/1139), part of [loom#1128](https://github.com/tunnel49/loom/issues/1128).

## What Changes

- A repository says it in its own `catalog-info.yaml`, with the label `tunnel49.net/unsigned-tasks: allowed`. Without it, its Tasks need a signed
  approval.
- When an approval is needed, the run's page says what in the catalogue makes it so.
- A catalogue that can't be read means that an approval is needed. It no longer fails a job by itself.
- `config/unsigned-repositories.yaml` goes, with the code that reads it, and nothing in loom lists these names in its place.

## The catalogue

Each repository has the file in its root. It holds one entity. With the label, that of loom-e2e begins like this:

```yaml
apiVersion: backstage.io/v1alpha1
kind: Location
metadata:
  name: loom-e2e
  labels:
    tunnel49.net/unsigned-tasks: allowed
```

## How it is read

- **From GitHub's API, with the job's own token:** `GET /repos/tunnel49/<repository>/contents/catalog-info.yaml?ref=main`. In both jobs, the step that
  decides is `go run ./cmd/needs-signature`. It has the token as `GH_TOKEN`, the name that `internal/github` reads
  ([loom#1138](https://github.com/tunnel49/loom/issues/1138)). The repositories are public, so the token of a job in loom is enough.
- **Missing or unreadable:** the catalogue is missing when GitHub answers 404. All else that goes wrong is a catalogue that can't be read.

## What the page says

The first of these that holds, here for dialekt:

| What was found | On the page |
|---|---|
| It can't be read | warning: `Tasks in tunnel49/dialekt need a signed approval: its catalog-info.yaml on main couldn't be read: <what went wrong>` |
| No such file | notice: `Tasks in tunnel49/dialekt need a signed approval: it has no catalog-info.yaml on main` |
| Another kind or name | notice: `Tasks in tunnel49/dialekt need a signed approval: its catalog-info.yaml on main isn't a Location named dialekt` |
| No label | notice: `Tasks in tunnel49/dialekt need a signed approval: its catalog-info.yaml on main has no label tunnel49.net/unsigned-tasks` |
| Another value, such as `no` | notice: `Tasks in tunnel49/dialekt need a signed approval: the label tunnel49.net/unsigned-tasks in its catalog-info.yaml on main is "no" and not "allowed"` |

## Limits to hold to

- No file in `.github/` changes, and the build works without a change there. A push starts the sandbox's trial only for the packages that
  `sandbox.yaml` lists under `paths`, so the code that reads the catalogue stays in `internal/signedbuilds` or another of those.
- Loom's other lists of repositories stay as they are: which are reviewed, scored, shown on the board, and merged without an approval.
- The action `signed-task`, and who may approve, stay as they are.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `signed-builds`

## Impact

- `internal/signedbuilds`, `cmd/needs-signature`, `config/unsigned-repositories.yaml`, `docs/design.md`, `docs/factory-loop.md` and `docs/sandbox.md`. No new
  dependency.
- **loom-template needs approvals from now on,** and gets no label, since a repository made from it would copy it. dialekt needs them as before.
- **Before the build:** [loom#1138](https://github.com/tunnel49/loom/issues/1138) is done. It brings the token, and takes the list out of the comments in
  `.github/workflows/` and out of decision record 0044. After the build, a search for `unsigned-repositories` finds nothing outside
  `openspec/changes/archive/`.
- **Before the merge, by hand:** the label is on `main` of loom, loom-e2e, starling, tackler, temple and weave, each time on a `Location` with
  the repository's name. Someone looks at all six files. A repository without it stops building Tasks that nobody approved as soon as this is merged.
- **After the merge, by hand:** a build of a Task without a signed approval in loom-e2e goes on. One of a dialekt Task that nobody approved stops before
  any agent starts, and its page says that the Task isn't signed and why it has to be.
