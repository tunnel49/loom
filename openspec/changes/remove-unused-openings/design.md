## Summary

We want the code and the documentation of the sandbox to show only what is there. The sandbox is where the factory's agents
work. Its code has three things that no step uses: a second container for running tests, extra disk space, and connections to
other servers. The long page about the sandbox also describes checks that were never built. Why does that matter? Because
people and agents read it, and take it for real. With this change the three things go, and the page describes only what exists.
Does anything work differently? Not for the steps we have. But a step that asks for the extra disk space, for example, is now
refused, where today it starts without it. So what could go wrong? A test that goes could also have shown something that we
still need, so the proposal lists what each test showed and where that is still tested. If you say yes, the old plans can only
be found in the history.

## Script

Setting: a person writes the definition of a new step.

Actors: Narrator; Author, who writes the definition; Prepare, the job that reads it.

### Scene 1: A setting that did nothing

**Author:** The page says that I can ask for four gigabytes of extra disk space. I put that in the definition.

**Prepare:** I don't know that setting. The step doesn't start.

**Narrator:** Until now the step would have started, without the extra space and without a word about it.

*A setting that doesn't exist*

### Scene 2: What a removed test also showed

**Narrator:** One of the tests that go also showed that Go doesn't try to download a newer version of itself, which can't work
without a network. Another test now shows that in the agent's own container.

*A Go module that names a newer toolchain*

## Choices

- **The page is cut in the same change as the code.** The two could be built apart. But the unused parts are woven through
  the same paragraphs as those that were never built, so two changes would rewrite the same text twice. Nearly all of the
  page's difference should be lines taken out.
- **The design of what was never built isn't kept elsewhere.** Checks of what the tests show have issues of
  their own ([#492](https://github.com/tunnel49/loom/issues/492), [#502](https://github.com/tunnel49/loom/issues/502),
  [#504](https://github.com/tunnel49/loom/issues/504)). Whoever designs them finds the old text in git's history, and the
  choice that later changes hold to, rules in CEL over facts, is in ADR 0033.
- **Two requirements are replaced or removed, not modified.** OpenSpec refuses a modified requirement that drops a scenario.
