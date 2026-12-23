# Who may start an agent follows from their role on the repo

**Decided:** an operator is anyone with Admin or Maintain on the repo. Only an operator starts implement,
fix, chat and merge. For the sandbox's steps, Write in loom is enough, both to start a step and to be the
last to write its issue.

**For your change**
- The agent job's first step checks the role with `.github/actions/operator`. An `if:` can't look it up, and
  a label proves nothing, since Triage can add one.
- Never name a person in code or config.
- When a bot starts the run, tie it to an operator some other way: fix goes by who set the label, merge by
  who approved the commit.

**Turned down**
- A list of names, or a team copied into a variable: has to be kept in step by hand.
- Looking up a team at run time: an App's key in every agent run.

**Look again when** someone other than the owner gets Write in loom.

**Evidence:** 2026-12-09, amended 2026-12-21 and 2026-12-22, [options and the rule per agent](evidence.md).
