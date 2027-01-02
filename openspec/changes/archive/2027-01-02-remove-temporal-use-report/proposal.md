## Why

After each run of a flow, a report counts what Temporal billed and opens an issue when a limit is passed. Its test of a cancelled build
can fail in a pull request that has nothing to do with the report: it expects 4 Actions, the report works out the tries from the time that
passed, and on a machine that is half a second slow it counts one more. The report is also code, tests and a spec to maintain, and it is
no longer wanted: the job that ran it stops doing so.

Task: [loom#1195](https://github.com/tunnel49/loom/issues/1195), part of [loom#1182](https://github.com/tunnel49/loom/issues/1182).

## What Changes

- The report on what Temporal bills goes, with its warnings: the command `build/cmd/use`, everything in `build/use.go` that only the
  report uses, and its tests and their helpers in `build/use_test.go`.
- Nothing takes its place: no other report, warning or link.

Limits to hold to:

- `dial` stays in `build/use.go`, with its lines as they are: the job of the flows connects to Temporal with it. No test runs its line for
  Temporal's key, and ci holds a pull request that moves or changes a line that no test runs.
- `temporalServer` stays in `build/use_test.go` with what it needs (`startTries`, `watchForAddressInUse`, `addressInUse`) and the test
  `TestTheWriterFindsAddressInUse`. The tests in five other files start Temporal's local server with it.
- Decision records and archived Changes stay as they are, also where they speak of the report.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `temporal-use`

## Impact

- `build/cmd/use/`, `build/use.go`, `build/use_test.go` and `docs/factory-loop.md`. No dependency changes.
- Before the pull request that builds this is merged, the step "Show what Temporal billed" has to be gone from
  `.github/workflows/build.yaml` on `main` ([loom#1194](https://github.com/tunnel49/loom/issues/1194)). It runs `build/cmd/use`, so
  otherwise every run of a flow fails at its end. Workflows aren't part of this Change: a mention of the report that is still there is
  left alone, and named in the report on the work.
- By hand, in `FACTORY.md`: the line on `build/` no longer names "the report of what Temporal bills for it".
- By hand, after the merge: a `docs` pull request archives this Change and deletes the folder `openspec/specs/temporal-use/`. The pull
  request that builds this can't, since finalize refuses to remove a spec's last requirement. It says so under "Not archived", as expected.
