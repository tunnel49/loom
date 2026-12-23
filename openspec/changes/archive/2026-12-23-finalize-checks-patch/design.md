## Context

`internal/result` applies a patch to the index of a checkout and compares the paths that changed with
the policy. The act job uploads the patch encrypted.

## Goals / Non-Goals

**Goals:** a job that runs that check for every step.

**Non-Goals:** a push token, a pull request, the verify job.

## Decisions

1. **finalize reads the definition from its own checkout of loom.** Every job of a run checks out the
   same commit of loom, so it is the definition prepare handed on, without a second artifact to decrypt.
2. **prepare gives the commit's SHA as a job output.** A step started for "the latest on `main`" names
   no commit, and `main` can move while the agent works.
3. **The result is an annotation, not a job summary.** The agent chooses the file names. In an
   annotation they need one escaping, GitHub's own for a workflow command's text; a summary would
   render them as Markdown and need the log handled as well.

## Risks / Trade-offs

- An agent that rightly changes nothing ("I couldn't, because…") gets a red run. → The message points to
  the agent's report in the act job's log.
