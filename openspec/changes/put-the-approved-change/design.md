## Summary

In dialekt, a Task is approved together with its change to the specifications. But somebody then has to copy that change into the project by
hand, and a copy can go wrong. From now on the factory does it. Before an agent starts, the approved change is already in the specifications. The
agent can read them, and can't touch them. At the end, a job that the agent never reaches puts the same change in once more, and that is what the
pull request brings. What if the Task is approved again in the meantime? The pull request keeps the change that the agent worked from, and the next
fix brings the newest one. So what could go wrong? If a change doesn't fit the specifications, the work stops before the agent starts, and the page of
the run says why. And we build dialekt from its source inside two of our own jobs, one of which can write to our projects. So the version we name
there has to be one that we have reviewed. A person has to add some lines to our workflows before this is merged. If they are forgotten, work
on a Task with an approved change stops until they are there. Projects that don't sign their Tasks notice nothing. If you say yes, you say yes to that, and
to this: what an agent or a person writes into the specifications of such a pull request doesn't last. Only an approval changes them.

## Who puts the change in

```mermaid
sequenceDiagram
    participant C as Signed copy
    participant P as prepare
    participant A as act
    participant F as finalize
    participant R as Pull request
    C->>P: the approved change
    P->>P: dialekt put, into the files of a commit on main
    Note over P: Doesn't fit: the Step stops here
    P->>A: the files with the change in place
    P->>A: the change, encrypted
    P->>F: the change's SHA-256
    A->>A: the agent works
    A->>F: the agent's patch, and the change unopened
    F->>F: dialekt put, on its own checkout
    F->>F: checks and adds the agent's patch
    F->>R: one commit with both
```

## The lines in the workflows

A person writes these. Two things in the new action couldn't be looked up from loom, and have to be compared with dialekt's own repository first: the commit, and
that `dialekt put` takes the file with the change as its argument and works in the folder that it is started in. If it is called in another way, only
the line that starts with `exec` changes.

`.github/actions/dialekt/action.yaml` is new:

```yaml
# dialekt — builds dialekt at the version that loom uses, and gives the program that puts a Task's approved change into the
# specifications (openspec/specs/approved-change). This is the only place that names the version. What is built here runs in jobs that can
# sign in to Google Cloud and, in finalize, as the App: name only a commit on dialekt's main.
name: dialekt
description: Build dialekt at the version that loom uses

outputs:
  put:
    description: >-
      Path of a program that puts a change into the specifications. Start it in the root of a repository's files, with the absolute
      path of a file with the change
    value: ${{ steps.build.outputs.put }}

runs:
  using: composite
  steps:
    - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
      with:
        repository: tunnel49/dialekt
        ref: <the full ID of a commit on dialekt's main that has dialekt put>
        path: dialekt
        persist-credentials: false

    - id: build
      shell: bash
      working-directory: dialekt
      env:
        CARGO_TARGET_DIR: ${{ runner.temp }}/dialekt
      run: |
        cargo build --release --locked --bin dialekt
        cat > "$RUNNER_TEMP/put-change" <<END
        #!/bin/sh
        exec "$CARGO_TARGET_DIR/release/dialekt" put "\$1" >&2
        END
        chmod +x "$RUNNER_TEMP/put-change"
        echo "put=$RUNNER_TEMP/put-change" >> "$GITHUB_OUTPUT"
```

In `sandbox.yaml`, the job `prepare` gets an output, a step right after `signed`, and a line in the `env` of the step `seal`:

```yaml
    outputs:
      approved-change: ${{ steps.seal.outputs.approved-change }}
```

```yaml
      - name: Build dialekt, which puts the approved change into the specifications
        id: dialekt
        if: steps.signed.outputs.change != ''
        uses: ./loom/.github/actions/dialekt
```

```yaml
          PUT_CHANGE: ${{ steps.dialekt.outputs.put }}
```

In the same file, the job `finalize` gets a line under `with`:

```yaml
      approved-change: ${{ needs.prepare.outputs.approved-change }}
```

In `finalize.yaml`, there is a new input, a step right after `actions/setup-go`, and two lines in the `env` of the step `check`:

```yaml
      approved-change:
        description: The SHA-256 of the approved change that prepare put into the specifications (empty, none)
        type: string
        required: false
```

```yaml
      - name: Build dialekt, which puts the approved change into the specifications
        id: dialekt
        if: inputs.approved-change != ''
        uses: ./loom/.github/actions/dialekt
```

```yaml
          APPROVED_CHANGE: ${{ inputs.approved-change }}
          PUT_CHANGE: ${{ steps.dialekt.outputs.put }}
```

All three jobs check out the same commit of loom, the one that the run started from, so `prepare` and `finalize` build the same version.

## Choices

- **The change goes into a commit on `main`, and not on top of the pull request.** A pull request that has the change, or an older one, would
  need loom to find out which, and to take the older one out again. Starting from `main` gives the right files in every case.
- **`prepare` hands the change on, and `finalize` doesn't ask for the signed copy.** Asking again could give a newer approval than the one that
  the agent worked from.
- **A small program stands between loom's code and `dialekt put`.** So how dialekt is called stands next to its version, and a new version that is
  called in another way changes one file.
- **A commit on `main` is reviewed as it is.** The change is in it once its pull request was merged, and putting it in again would stop the review.
