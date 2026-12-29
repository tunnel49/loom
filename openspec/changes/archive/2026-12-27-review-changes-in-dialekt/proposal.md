## Why

The factory is to write the code of [dialekt](https://github.com/tunnel49/dialekt), a language for executable
specifications. dialekt will decide whether other repositories' tests pass, so a mistake in it can hide mistakes everywhere
else. Two lists in loom don't name it yet. Without the first, a build or a fix in dialekt ends with a pull request that no
reviewer has looked at. Without the second, dialekt's issues and pull requests aren't on the board Weave, where we see what
is open.

A review's findings are public, which is why each repository is named before it is reviewed. dialekt is a public repository
too, and its findings may stand openly.

Task: [loom#848](https://github.com/tunnel49/loom/issues/848), part of [loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

loom's two lists of repositories name dialekt:

- A commit that a build or a fix pushes in dialekt is reviewed as one in loom or loom-e2e is, by the same reviewers. The flow
  `review` takes a commit in dialekt.
- dialekt's open issues and pull requests come onto the board.

## Limits to hold to

- Only dialekt is added. tackler's and temple's changes stay without a review.
- On the board dialekt is listed by name, beside tackler and weave. It doesn't have the topic `loom`, since Tackler sets it up
  and loom's repository settings aren't to be applied to it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-build`: modifies "A build has its change reviewed". Only the sentence that names the repositories changes.
- `pull-request-fix`: modifies "A fixed pull request is reviewed", which names the same repositories and says that no other's
  fixes are reviewed. Only that sentence changes.

`commit-review` stays as it is: it goes by the repositories whose changes a build has reviewed. So does `project-intake`,
which covers every repository that is listed by name.

## Impact

- `reviewed` in `build/build.go`, which the flows `build`, `fix` and `review` share, and `project.repositories` in
  `config/planning.json`, with the note `_repositories` above it.
- `tests/run.sh` runs the scripts with loom's own `config/planning.json` against `tests/fixtures/org.json`. The stand-in for
  GitHub answers 404 for a repository that isn't in that file, and the scripts then stop. So the file needs dialekt too, or
  the tests of planning and intake fail. `tests/run.sh` needs `jq`. Where the sandbox has none, ci is the first to run it.
- The comments at the top of `config/sandbox/review.yaml` and `config/sandbox/review-with-history.yaml`, and
  `docs/factory-loop.md`, `docs/sandbox.md` and `docs/setup.md`, name the repositories.
- No workflow file and no permission changes.
- A build or a fix in dialekt takes longer by its reviews: four, one after the other, each for up to 30 minutes. The next
  flow in dialekt waits for them.
- The reviewers can read dialekt's code from the start. They can run its tests only once the factory can build Rust
  ([loom#845](https://github.com/tunnel49/loom/issues/845), [loom#846](https://github.com/tunnel49/loom/issues/846)). This
  change can be built before or after those.
- An issue in dialekt comes onto the board at intake's next sweep, which GitHub starts a few times a day. A pull request
  comes then too, or when the title check of a pull request in loom finishes.
