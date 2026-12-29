# A hook for an agent has to earn its place in the logs

**Decided:** a hook that does some of an agent's work for it is added only when the logs of real runs show what it would
save or catch. So far there is one: all tests run once when the building agent says that it is done, while it can still
put right what fails ([loom#1023](https://github.com/tunnel49/loom/issues/1023), not built yet).

**For your Change**
- Count first how many turns go to nothing but the command, and how often it runs again with nothing changed. That it is
  common is no reason: agents run the usual commands in turns that they need anyway.
- A hook only checks. It changes no file, since the agent may go on.
- Hooks that limit what an agent may do are another matter.

**Turned down**
- Tests after each turn that changed a file ([loom#895](https://github.com/tunnel49/loom/issues/895)): builds took as
  many turns as before, and in 24 of 124 turns the same tests ran twice.
- Hooks for common commands, such as `ls`, `grep` and `go vet`: they would save few turns.

**The strongest case against:** few runs have been counted, and a hook may help in ways that turns don't show.

**Look again when** the daily report ([loom#896](https://github.com/tunnel49/loom/issues/896)) shows a command that
takes many turns of its own. Checking a design may be one, once the agents have OpenSpec
([loom#998](https://github.com/tunnel49/loom/issues/998)).

**Evidence:** 2026-12-29, 261 sessions of three days, and nine builds with the hook of loom#895. The numbers are on the
issues above. The run at the end was tried only with a stand-in for the model.
