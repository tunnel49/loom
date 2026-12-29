# The factory doesn't format its agents' code

**Decided:** no Step formats the code that an agent hands over. The agents do it themselves, as `FACTORY.md` tells them.

**For your Change**
- Don't add formatting to a Step, a hook or the finalize job.
- If it is needed one day, the Step does it once the agent has ended for good. Never in a hook: the agent may go on
  working, and would find its files changed.

**Turned down**
- Formatting after the agent has ended ([loom#1028](https://github.com/tunnel49/loom/issues/1028)): it would have
  changed no file and saved no turn.

**The strongest case against:** nothing checks the formatting, in ci either. An unformatted file is noticed only if
somebody looks.

**Look again when** an unformatted file shows up, or `gofmt` is to go from what the agents are told.

**Evidence:** 2026-12-29. In the newest 25 pull requests with Go code that the factory built, all 185 Go files were
formatted when they were opened. In nine builds the agents ran `gofmt` in 25 of 124 turns, always in a command that also
did something else.
