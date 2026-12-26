## Why

A review that found nothing looks the same whether its agent read the whole change or none of it: it hands on its commit
and three zeros. Soon that answer is to let a pull request merge without a person. Others have been caught by this: the
[agent-run security scan of another software factory](https://www.electrictwin.com/blog/software-factory) was green for a
week while there were real flaws, until each check had to show what it had covered.

Task: [loom#630](https://github.com/tunnel49/loom/issues/630), part of
[loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- A review names each changed file whose change its agent wasn't shown, on the run page and in what it hands on.
- What it hands on names the reviewing step too, so that several reviewers can be told apart.
- A review that missed a file still passes, and its findings count as before. Whoever uses the review decides what a
  missed file means.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-result`: adds "A review says which changes its agent wasn't shown", and modifies "A run hands on what its review
  counted".
- `step-artifacts`: modifies "Every artifact is encrypted", where the artifact `review` now also names files.

## Impact

- `internal/act`, `internal/finalize`, `internal/findings` and `docs/sandbox.md`. No workflow file changes, and the agent is
  told nothing new.
- The act job finds it out and hands it to finalize beside the findings, in the same encrypted result. finalize puts it in
  `review.json`, with the step from `STEP`. The names of the files are public already, in the commit.
- The change is `change.diff` in the root of the commit's folder, one part for each file. What the agent was shown is in
  Claude Code's output, a line of JSON for each message: a line of type `user` holds the tools' answers, as `tool_result`
  in `message.content`, whose `content` is a text or a list of texts.
- The tool `Read` puts a line number before each line and cuts long files and lines, and `Bash` cuts long output. So the
  lines are looked for within the answers' lines, over all answers together, and what was cut wasn't shown.
- It goes by what the tools gave back and never by what the agent says it read. It shows that the change was read, and
  not that the review was good.
