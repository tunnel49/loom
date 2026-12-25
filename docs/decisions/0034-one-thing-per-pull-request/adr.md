# Each design pull request holds one change or one record

**Decided:** work is designed apart from the code. An idea can be of any size, up to a whole game. It is discussed on
its issue and leads to as many Stories, decisions and Tasks as it takes, over time and in any repository. Only a Task
is small: one change. Each OpenSpec change and each decision record gets a pull request of its own, which a person
approves. Neither kind merges by itself.

**For your change**
- Discuss on the issue. Comments on a pull request are for details of its text.
- A choice that binds later changes gets its record in a pull request of its own, merged before the change that
  rests on it. This replaces "together with the proposal" in [0023](../0023-decisions-are-read-at-design/adr.md).
- One Task serves both the change and its code. The change's pull request says `Refs`, the code's says `Closes`.
- `factory-merge` never merges a change or a record, even where it merges code
  ([0026](../0026-an-app-merges-in-factory-repos/adr.md)).

**Turned down**
- A change and a record in one pull request: a record is a decision, and approving the one would approve the other
  unnoticed.
- A chat, such as Slack, as the place to discuss: the reasons would then be somewhere other than the work.

**Look again when** people approve changes without having anything to say about them.

**Evidence:** 2026-12-23, a choice of how to work. Changes already go this way, but no idea has been
through all of it ([#471](https://github.com/tunnel49/loom/issues/471)).
