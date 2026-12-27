## Why

A design is written to be heard, and a workflow in `tunnel49/starling` turns it into a page that plays it
([loom#652](https://github.com/tunnel49/loom/issues/652)). But nothing starts that workflow. Every page up to now was
made because somebody asked for it, and by then the design had often been read already.

Task: [loom#653](https://github.com/tunnel49/loom/issues/653), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

When the step `propose` has opened a pull request, its job finalize asks `tunnel49/starling` to record the design. The
flow `propose` then waits for that recording, and its run page links it or says why there is none.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-result`: adds "A proposal's design is recorded on request".
- `change-writing`: adds "The flow follows the recording".

## How the two talk

`go run ./cmd/finalize request-recording` is a run of its own in the job finalize, after `open-pull-request` and before
the artifact `pull-request` is uploaded. Its environment has `STEP`, `REPOSITORY` (such as `tunnel49/loom`), `ISSUE`,
`COMMIT_DIR` and `UPLOAD_DIR`, as `open-pull-request` has them, and in `GH_TOKEN` a token that can write contents in
`tunnel49/starling` and nowhere else. What `open-pull-request` left in `UPLOAD_DIR` says which pull request it is, and
its commit.

It asks with one request to GitHub's API, `POST /repos/tunnel49/starling/dispatches`, which answers 204:

```json
{
  "event_type": "record-a-design",
  "client_payload": {
    "repository": "loom",
    "issue": 652,
    "pull_request": 690,
    "commit": "<the full SHA that finalize pushed>",
    "change": "publish-the-recording"
  }
}
```

The change is the folder under `openspec/changes/` that the pull request adds or changes, and its design is that
folder's `design.md`. What became of the request goes in `recording.json` in `UPLOAD_DIR`, and so in the same artifact:

```json
{"asked": true, "why": ""}
```

`why` holds GitHub's message when the request failed. When there is no design there is no file, and the flow takes a
missing file for "nothing was asked for".

GitHub's answer doesn't name the run that it starts. The flow finds it among the runs of `tunnel49/starling`
(`GET /repos/tunnel49/starling/actions/runs?event=repository_dispatch`): its title is `<repository>#<issue>`, such as
`loom#652`, and it was created after the step's run. The repository is public, so the token that the flow has can read it.

## Limits to hold to

- A recording never decides whether the step or the flow succeeds.
- The flow waits by the rules that it has for a sandbox run: with one Activity that looks again by itself, so that
  Temporal bills little for the wait.
- The page's address is `https://tunnel49.github.io/starling/<repository>-<issue>.html`.

## Impact

- The code is in `internal/finalize` and `build/`. The factory builds it.
- By hand, after its merge, since it is a workflow file: two steps in `.github/workflows/finalize.yaml`. One signs in as
  the App `tunnel49-loom-finalize`, for `starling` alone and with `contents: write`, and one runs the command above. Both
  run only for the step `propose`, and may fail without failing the job. Until then there is no `recording.json`, and the
  flow does what it does today.
- That sign-in needs the App on `starling` ([loom PR 635](https://github.com/tunnel49/loom/pull/635)), and the recording
  needs [loom#652](https://github.com/tunnel49/loom/issues/652) built.
- The job that runs the flow gets no new right. The App trusts only the job finalize, and that stays so.
- A design that a person changes on the pull request afterwards isn't recorded again by this.
