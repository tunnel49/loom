# Low-risk code from the factory merges without a person, in loom too

**Decided:** a factory pull request merges without a person's approval when no reason for a person applies: it is
code, builds a change that a person approved, stays within the repository's short list, and every reviewer has
read it and found nothing to fix. An App that only merges does it. Everything else needs an approval.

**For your change**
- loom has a short list: only code that no step, build or merge runs. A folder is added once there is a record
  of how it went. The code that decides what merges never goes on it.
- A design, a decision or text alone always waits for a person.
- A repository joins by hand: the list in loom, and the App installed on it. Never tackler.
- What may be merged is decided in the workflow `factory-merge` and its spec. GitHub doesn't know the
  conditions, so each one has a test.

**Turned down**
- All code the factory builds in loom: a mistake could weaken the sandbox before anyone looks.
- An exception from the approval for whole repositories: everyone with write access would skip it.
- A bypass for `tunnel49-loom-finalize`: its job handles the agent's patch.

**Look again when** a folder is to be added, or after about 30 merges without a person.

**Evidence:** 2026-12-24, [the rule, and what it would have merged](https://github.com/tunnel49/loom/issues/306#issuecomment-8016692718).
