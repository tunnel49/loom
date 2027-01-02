## Why

Which repositories have their changes reviewed stands in a list in loom's code, `reviewed` in `build/build.go`. Getting
on it took a Change in loom each time: for loom itself ([loom#526](https://github.com/tunnel49/loom/issues/526)) and for dialekt
([loom#848](https://github.com/tunnel49/loom/issues/848)). weave isn't on it, so no reviewer reads what the factory builds there, and the run's page
doesn't say so. The list is there because a review's findings are public, so each repository has to agree to it. It can do that in its own
catalogue, as it does for Tasks without a signature.

Task: [loom#1157](https://github.com/tunnel49/loom/issues/1157), part of [loom#1155](https://github.com/tunnel49/loom/issues/1155).

## What Changes

- A repository has its changes reviewed when its own `catalog-info.yaml` has the label `tunnel49.net/factory-review: allowed`. This holds for
  the flows `build`, `fix` and `review`, and for a build in the flow `task`.
- Where nothing is reviewed, the run's page says why. `build` and `fix` still succeed, and `review` still fails.
- The list `reviewed` goes, and no other list of names takes its place.

## The catalogue

The file is in the root of the repository. It holds one entity. With the label, that of loom-e2e begins like this:

```yaml
apiVersion: backstage.io/v1alpha1
kind: Location
metadata:
  name: loom-e2e
  labels:
    tunnel49.net/factory-review: allowed
```

`GET /repos/tunnel49/<repository>/contents/catalog-info.yaml?ref=main` gives it, as JSON with `type`, `encoding` (`base64`) and `content`, which
has line breaks in it. The token that the flows' job has already is enough, since the repositories are public. The catalogue is missing when GitHub
answers 404. All else that goes wrong is a catalogue that can't be read.

## What the page says

The first of these that holds, here for tackler. In the flows `build`, `fix` and `task` it is a notice or a warning, and in the flow `review`
the error that it fails with:

| What was found | On the page |
|---|---|
| It can't be read | warning: `tackler's changes aren't reviewed: its catalog-info.yaml on main couldn't be read: <what went wrong>` |
| No such file | notice: `tackler's changes aren't reviewed: it has no catalog-info.yaml on main` |
| No label that counts | notice: `tackler's changes aren't reviewed: its catalog-info.yaml on main has no label tunnel49.net/factory-review: allowed on a Location named tackler` |

## Limits to hold to

- `build/` is a Go module of its own and can't use `internal/signedbuilds`, which reads the same file for another label. It gets a small reader of
  its own, with the call to GitHub and the YAML module that it has already. `internal/signedbuilds` and both `go.mod` files stay as they are.
- No file in `.github/` changes, and the build works without a change there.
- Loom's other lists of repositories stay as they are: which are scored, shown on the board, and merged without an approval.
- Which Steps review, and what a reviewer does, stay as they are.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-build`
- `pull-request-fix`
- `commit-review`

## Impact

- `build/`, comments in `config/sandbox/`, `docs/design.md`, `docs/factory-loop.md` and `docs/sandbox.md`. No new dependency.
- The Change of [loom PR 1270](https://github.com/tunnel49/loom/pull/1270), for reviewers that run only after a fix, modifies two of the same
  requirements and is built first. The texts here already hold what it adds.
- **Before the merge, by hand:** the label is on `main` of loom, loom-e2e and dialekt, each time on a `Location` with the repository's name. loom has
  it. dialekt may still need the whole file. It gets this label alone there, since `tunnel49.net/unsigned-tasks` would end the signed approval of
  its Tasks. A repository without the label gets no reviews as soon as this is merged.
- **The merge, by hand:** while no flow is open in Temporal. One that a lost job left at its reviews can't go on with the new code.
- **After the merge, by hand:** the flow `review` runs the reviewers for a commit in loom, loom-e2e, dialekt and, once it has the label, weave. For one
  in tackler it fails and says why.
