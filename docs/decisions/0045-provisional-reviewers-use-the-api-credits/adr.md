# Provisional: the reviewers use the plan's monthly API credits

**Decided:** the reviewers sign in to Claude's API without a stored key, and the plan's monthly API credits pay for them. When
the credits can't pay, the subscription does, as for every other Step ([0003](../0003-claude-credential/adr.md)).

**For your Change**
- The settings `CLAUDE_FEDERATION_RULE`, `CLAUDE_ORGANIZATION` and `CLAUDE_WORKSPACE` turn it on. Without them the subscription pays for all.
- Reviews in loom stay on the subscription until the sign-in is renewed while the agent works: it lasts ten minutes, and one in
  four of them takes longer.
- The credits are the cap on the spending: the organization in Claude's Console has no payment method. Keep it so.

**Turned down**
- A Console API key: it would have to be stored, and it doesn't expire by itself.
- Every Step on the credits: $100 lasts little more than a day, and a build that stops halfway loses more than a review.
- Waiting for the rule that chooses for each Step ([loom#1166](https://github.com/tunnel49/loom/issues/1166)): the week it is meant for would be over.

**The strongest case against:** in a week that wouldn't fill up, this spends credits while weekly allowance goes to waste.

**Look again when** loom#1166 chooses for each Step, or a review fails because the credits ran out halfway.

**Evidence:** the credits pay for Claude Code with such a token ([the first
review](https://github.com/tunnel49/loom/actions/runs/52960205253), 2026-12-31), and [a longer
one](https://github.com/tunnel49/loom/actions/runs/53268671394) lost its work after ten minutes. The cost is from 533
runs, 2026-12-25 to 30. It couldn't wait, since 86 % of that week's limit was used with 66 hours left.
