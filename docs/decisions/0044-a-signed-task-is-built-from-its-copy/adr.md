# A signed Task is built from its signed copy, and its Change from there too

**Decided:** in a repository whose Tasks are signed, an agent that builds, corrects or reviews gets the title, the text
and the Change as they were approved. All three come from the signed copy
([weave/ADR-0035](https://github.com/tunnel49/weave/blob/main/docs/decisions/0035-an-approved-task-is-signed/adr.md)).
In every other repository [0029](../0029-provisional-the-agent-can-run-its-scenarios/adr.md) still holds.

**For your Change**
- Take nothing from the issue itself, since it may have been edited. If there is no signed copy that counts, stop.
- The Change isn't on `main` before the build. The build's pull request brings it, with the code.
- A copy without a Change is a Task that changes no specification. Tell the agent so.
- A repository's Tasks count as signed unless the repository is excepted (spec `signed-builds`), so a forgotten one is stopped.

**Turned down**
- Merging the Change to `main` first, as in 0029: a second approval for the same text, and `main` would say what isn't
  built yet.
- Giving the agent the Change without the Task's text: what the Task assumes stands only there.

**The strongest case against:** two ways to give an agent its Change, until every repository has moved.

**Look again when** the last repository leaves OpenSpec, since 0029 can go then.

**Evidence:** 2026-12-29. A job in loom
[read a signed copy of dialekt's](https://github.com/tunnel49/loom/actions/runs/52631016948) and got exactly the approved
text. No agent has built from one yet.
