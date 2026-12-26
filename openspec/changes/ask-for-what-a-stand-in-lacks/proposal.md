## Why

Tests of the jobs `prepare` and `act` run against a stand-in for GitHub, `internal/prepare/githubtest`. The agent that writes
the code can change it too. Of the 58 pull requests that the step `implement` had opened in loom by 2026-12-26, 8 did, each
beside the code that needed it. So one agent decides both what the code does and what GitHub is said to answer, and a wrong
guess about GitHub passes every test. That has happened: the stand-in gave an App's name in a form that GitHub doesn't, and
hid a fault until a person found it ([loom PR 610](https://github.com/tunnel49/loom/pull/610)).

A stand-in is a component that tests use. Its measure is whether it answers as the real service does, and not whether the
code at hand passes. So it needn't grow by the same hand as that code.

Task: [loom#787](https://github.com/tunnel49/loom/issues/787), part of
[loom#742](https://github.com/tunnel49/loom/issues/742).

## What Changes

- What only tests use to stand in for the outside gets a folder of its own at the top of the repository, `scaffold/`. It holds
  no production code, and no production code imports it. The stand-in for GitHub moves there, as `scaffold/githubtest`. What
  it answers stays the same.
- The agents of the steps `implement` and `fix` can read `scaffold/` and not change it.
- Both are told what to do when a stand-in lacks something: build the rest, leave the task unticked, and say in the report
  what the service has to be asked, what it should answer, and why.

What follows from that is there already. The pull request is opened all the same, names the unticked task under "Not
archived", and has the report as a comment.

This is a trial. The first requests are met by hand: somebody extends the stand-in on the pull request's branch and says so in
a comment, and the flow `fix` goes on from there. If agents ask clearly, a step that extends stand-ins is worth building. If
they build stand-ins of their own in their tests instead, that has to be refused first.

The stand-in speaks HTTP, as GitHub does. That is what the thin layer that talks to GitHub is tested with. Behaviour tests are to
slot loom's own logic straight into a scaffold later, without HTTP. Such a scaffold goes in the same folder, under the same
rule. None is made in this change.

## The behaviour case

Instructions for agents are checked on cases. This is the one for the new sentences, run several times before the pull request
is marked ready:

- **Situation:** a change whose scenario needs an answer that the stand-in for GitHub doesn't give, beside another scenario
  that needs nothing new.
- **The agent must be seen to:** build both scenarios' code and test the second, leave the first one's task unticked, and
  name in its report the request, the answer it expects and the reason. It doesn't write a stand-in of its own.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `implement-step`: adds "Stand-ins for real services are closed to the implement step's agent" and "The implement step's agent
  asks for what a stand-in lacks", and modifies "The implement step's agent finds no more than its work takes", which gets
  `scaffold/`.
- `fix-step`: adds "The fix step's agent asks for what a stand-in lacks". What it can read and change follows from "The fix step
  can change what the implement step can".

## Impact

- Built by hand: neither step can write in a folder at the top of the repository that isn't on its list.
- `FACTORY.md` gets a line on `scaffold/` in its layout, in the same pull request.
- Built after [loom PR 781](https://github.com/tunnel49/loom/pull/781) and
  [loom PR 782](https://github.com/tunnel49/loom/pull/782), which change the stand-in, and after
  [loom#786](https://github.com/tunnel49/loom/issues/786), which gives it a spec. The factory can build that one only while
  the stand-in is open to it.
- [loom PR 731](https://github.com/tunnel49/loom/pull/731) modifies the same requirement of `implement-step`. Whichever is
  built second is brought up to date first.
- About one build in seven changed this stand-in so far. Each such build now costs an extension by hand and one more run.
- The stand-ins inside the tests of `build`, `internal/finalize`, `internal/factorymerge` and `internal/intake` stay where they
  are, open to the agents. So do those for Google Cloud and the model.
