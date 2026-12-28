## Why

On 2026-12-26 a Claude session filed [loom#799](https://github.com/tunnel49/loom/issues/799), a test for something that had never gone wrong, and
started its build two and a half minutes later. Four reviewers read the result, and it waited two days for an approval. The person who had to
give it couldn't see why it had been made at all.

The factory asks who a piece of work would help, but only of a Story, when the flow `split` makes Tasks from it. A Task that is filed by hand
never meets that question. On 2026-12-28 that was so for 97 of the 99 open Tasks in loom. Asked it of loom#799, the factory turned it down in
2 of 2 tries.

Task: [loom#971](https://github.com/tunnel49/loom/issues/971), part of [loom#876](https://github.com/tunnel49/loom/issues/876).

## What Changes

- In loom, the flows `task`, `propose` and `build` start a step only for a Task that the flow `split` filed, or that somebody on a list filed.
  For any other they start nothing, and fail with the reason.
- The list is a setting in loom, and is empty.
- A Task filed before 2026-12-29 starts as today.

## Who filed a Task

The user that GitHub names as the issue's author, `user.login` in its API. The flow `split` files with its job's own token, so its Tasks have the
author `github-actions[bot]`. Who edited the Task later, set its label or started the flow doesn't matter here. The rule that whoever wrote the
issue last has Write stays as it is.

## The setting

`config/task-authors.yaml` is new:

```yaml
# Whose Tasks in loom the factory starts, beside those it made from a Story itself (docs/decisions/0040-only-tasks-from-a-story-start).
# GitHub logins. Empty: nobody's.
authors: []
# A Task filed before this time starts whoever filed it.
since: 2026-12-29T00:00:00Z
```

The flow reads it from the commit of loom that it runs from, as it does its code. A login is compared without regard to upper and lower case, as
GitHub does. A file that is missing, lacks either key, or has a key or a value of another kind fails the flow before any step.

## What the run says

> Nothing was started: loom#1001 was filed by `a-user`, and the factory starts only Tasks that it made from a Story. Say in a Story who this helps and start the flow `split` for it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `active-tasks`: adds "Only a Task that came out of a Story is started".

## Impact

- `build/`, `config/task-authors.yaml` and `docs/factory-loop.md`. No workflow file changes, and no App gets a new right. The tests that start a
  flow for a Task in loom need an author or a time for it.
- Tasks in other repositories start as today, since `split` works on loom's Stories only.
- The flows `fix`, `review`, `discuss`, `record` and `split` aren't touched.
- Decision record 0040 comes with this proposal.

Not in this change: a name on the list, a Story in another repository, and what becomes of a Task that nobody starts.
