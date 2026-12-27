## Why

A session is everything an agent did in one run of a step: each command, what came back, and each change. Today it is only in
the log of the run's job `act`. GitHub deletes that log after a while, and nothing on the issue leads to it. When two builds
of [loom#473](https://github.com/tunnel49/loom/issues/473) stopped at their limit
([loom#884](https://github.com/tunnel49/loom/issues/884)), a person had to find the logs and count by hand what the turns went
to.

With all sessions of a Task in one place, for good, what went wrong in a run, how big a Task was and how two prompts compare
can be worked out later, also for runs that nobody looked at in time. Runs that failed, were cancelled or reached a limit
count most.

Task: [loom#887](https://github.com/tunnel49/loom/issues/887), part of
[loom#209](https://github.com/tunnel49/loom/issues/209).

## What Changes

- Once a run of a step has ended, however it ended, the flow that started it reads the session from the log of the run's job
  `act` and saves it as an issue artifact on the issue that the step worked on. A review's goes on the Task whose change it
  reviewed.
- A long session is saved in numbered parts.
- A session that can't be saved is a warning on the flow's run page. It changes nothing about what came of the step.

## Capabilities

### New Capabilities

- `agent-sessions`: "Every run's session is saved on its issue", "A session is saved whole", "A run without a session saves
  nothing", "A session is saved once" and "A session that can't be saved is a warning".

### Modified Capabilities

None. The timeline that `change-build` describes gets one bar more for each run, and loses none.

## The session in the log

Each line of the log starts with a time and a space. What follows is a line of the session when it begins with `{"type":`, or
when it begins with `{` and has `"type":"result"` in it: Claude Code's last line can begin with another key. All other lines,
such as those of the model proxy, aren't part of it, also when they stand between two lines of the session.

- The lines are saved in the log's order, without the time and otherwise as the log has them, with a line break between them.
- They are never parsed to decide whether they are saved: GitHub masks what looks like a credential, so a few aren't valid
  JSON (5 of 357 in one run).
- The log also shows what the agent is told, before the session. A line there that begins the same way is saved with it. That
  is accepted, since it loses nothing.

## Limits to hold to

- An artifact of a session is named `implement run 52083190570`, or `implement run 52083190570 part 1 of 2` when there are
  several: the step's name and the ID of its run in GitHub.
- A part has at most 1,000,000 bytes of text, the size that was tried and came back byte for byte. The cut is never inside a
  character. The same log always gives the same parts, so that a second try can tell by the names what is there.
- The session never goes through Temporal, neither as what an Activity gets or gives nor in an error: Temporal limits and
  keeps what passes through it. What reads the log is also what saves it.
- The flow waits until the session is saved or given up, for at most 10 minutes for each run, and then goes on. This also
  holds for a flow that is cancelled: it saves the session of the run it stopped before it ends.
- The end of a step's span in Grafana stays the time at which its run ended.
- The flow asks GitHub to save in whichever repository the issue is, and has no list of repositories. The job's token writes to
  issues in loom only, so for an issue elsewhere GitHub refuses, and that is the warning.
- The issue's artifacts are listed only when an earlier try may have saved something, since the list holds the whole text of
  each.

## Impact

- `build/` and `docs/factory-loop.md`. The standard library is enough. The sandbox and the workflow files stay as they are:
  the job of `build.yaml` has `actions: write` and `issues: write` in loom already.
- All flows start their steps in the same way (`runStep`), also the second run after Claude's limit.
- When a flow fails, the run page today shows only the error and what the reviews found. The warning about a session has to
  be there too, also when the flow fails or is cancelled, or is finished by the job of another one.
- Temporal bills one Activity more for each run of a step, and more only when it is tried again.
- A flow that is open when this is merged can't go on, since its history lacks the new Activity. So the pull request is merged
  while no flow is open.
- A session is public in the log already. On the issue it stays until someone deletes it. The agent's container holds no
  secret.
- A flow that is terminated in Temporal, or never finds the run it started, saves nothing.
- No new decision record: the Task decides where sessions go, and that follows the records there are. GitHub is the record of
  what was done ([0022](../../../docs/decisions/0022-temporal-runs-the-factory/adr.md)), and every run is archived
  ([0018](../../../docs/decisions/0018-compare-on-real-work/adr.md)).
- Not in it: sessions of runs from before this change, a way to read or join sessions, issues in other repositories
  ([loom#897](https://github.com/tunnel49/loom/issues/897)), and leaving out the second copy of the tools' results that a
  session has.

GitHub's REST API, as this change needs it:

- **The job:** `GET /repos/tunnel49/loom/actions/runs/{run_id}/jobs` gives `jobs`, each with `id`, `name`, `conclusion` and
  `steps`. A job that was skipped has the conclusion `skipped`, and one that never got a machine has no steps. Neither has a
  session.
- **Its log:** `GET /repos/tunnel49/loom/actions/jobs/{job_id}/logs` redirects to the log as text.
- **Save:** `POST /repos/{owner}/{repo}/issues/{issue_number}/artifacts` with `{"name": "…", "type": "generic", "body": "…"}`
  answers 201 with the artifact. A name starts and ends with a letter or a number and holds only letters, numbers, spaces,
  periods, hyphens and underscores.
- **List:** `GET` on the same path, with `per_page` (at most 100) and `page`. It answers with a bare list, ordered by `number`,
  with no total and no `Link` header. Each entry has its `name` and its whole `body`.
- **Refusals** when saving: 403, 404, 410 and 422 are final. 429 (writes are throttled, with the delay after which to try again
  in the header `Retry-After`), any 5xx and an answer that doesn't come are tried again. When the job or its log is read, 404 is
  tried again too, since a run has only just ended.
