## Context

GitHub starts a run on request, answers with the run's ID, and has no way to say "start this only
once". The answer can be lost (a 502, a timeout, a Worker that dies), and a new run may show up in
GitHub's list of runs a little after it was started. Tried on GitHub: a run was listed 2.7 seconds
after the answer that gave its ID, and reading it by that ID half a second after the start answered 404.

## Goals / Non-Goals

**Goals:** a build that never starts its step twice, whatever is lost, and needs nothing from
`sandbox.yaml` but the title it gives its runs.

**Non-Goals:** more than one step; starting a build; hosting its Worker.

## Decisions

1. **The start is tried once.** After an answer that doesn't tell whether the run was started, the
   build looks for it for 5 minutes, by its title and start time. When it doesn't show up the build
   fails and says so, and a person decides. The alternative, starting again after looking, builds
   twice whenever GitHub lists the run later than the build looked, and GitHub is most likely to be
   late just when it loses answers.
2. **The build reads the run's status from GitHub; the step doesn't report back.** It then sees a run
   that was cancelled or never got a machine, and `sandbox.yaml` needs no Temporal key.
3. **Each read is an attempt of one Activity**, Temporal's own advice for checks this far apart: no
   Worker is needed between two reads, and the history doesn't grow. "Not finished yet" is a benign
   error, which the SDK doesn't log as a failure.

## Risks / Trade-offs

- When GitHub is down, a build fails instead of trying again. → Nothing was built, and starting it
  again is one press.
- A run of the same step on the same issue that someone starts by hand while the build is looking is
  taken for the build's own. → It does the same work.
