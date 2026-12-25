## Summary

The place where the factory's agents work has three doors that lead nowhere. One was for asking somebody else to run the tests,
but the agent runs them itself now. One was for extra disk space, and one for more connections to the outside. Nobody uses
them. So why bother? Because whoever reads the plans believes in them, and an agent that believes in a door will build on it. The
long page about this place is worse: it also describes guards and rooms that were never built. So what changes? The three doors go,
and the page tells only what is there. Will anything work differently? Not for the steps we have. But a step that asks for one of
those doors is now told no, instead of being ignored. What could go wrong? We could throw out a test that also proved something
about the agent's own room, or cut a true sentence from the page. So the proposal says what each test proved and where that
is still proved. If you say yes, the old plans live on only in the history.

## Script

Setting: someone wants to give a new step more disk space.

Actors: Narrator; Author, who writes the step; Factory, which runs it; Reader, who wants to know how the sandbox works.

### Scene 1: Today

**Author:** The page says that I can ask for four gigabytes of extra space. So I ask.

**Factory:** Fine. I start.

**Narrator:** There is no extra space, and nobody says so. The step fails much later, when its disk is full.

### Scene 2: From now on

**Author:** I ask for four gigabytes of extra space.

**Factory:** I don't know that setting. I don't start.

**Author:** Then I know at once that I have to find another way.

*A setting that doesn't exist*

### Scene 3: A test that proved two things

**Narrator:** One old test asked for the tests through the door that goes. It also proved that the agent's tools don't try to
download a newer version of themselves, which can't work without a network.

**Factory:** So I prove that in the agent's own room now, where it matters.

*A Go module that names a newer toolchain*

### Scene 4: The page

**Reader:** What stops an agent that uses too much memory?

**Narrator:** Until now the page named a limit that nobody had set. Now it names none, because there is none.

## Choices

- **The page is cut in the same change as the code.** The two could be built apart. But the unused parts are woven through
  the same paragraphs as those that were never built, so two changes would rewrite the same text twice. Nearly all of the
  page's difference should be lines taken out.
- **The design of what was never built isn't kept elsewhere.** Checks of what the tests show have issues of
  their own ([#492](https://github.com/tunnel49/loom/issues/492), [#502](https://github.com/tunnel49/loom/issues/502),
  [#504](https://github.com/tunnel49/loom/issues/504)). Whoever designs them finds the old text in git's history, and the
  choice that later changes hold to, rules in CEL over facts, is in ADR 0033.
- **Two requirements are replaced or removed, not modified.** OpenSpec refuses a modified requirement that drops a scenario.
