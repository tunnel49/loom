## Why

Loom's specs say what the code has to do, but most of them are prose that nobody runs, so a spec and its tests can part
without anyone noticing. The few that run ([loom#601](https://github.com/tunnel49/loom/issues/601),
[loom#603](https://github.com/tunnel49/loom/issues/603)) are made of whole sentences, each with a function of its own.
Every new thing to say took a new sentence, and nothing kept two sentences from meaning the same or almost the same.

dialekt replaces that list with a small language. It knows no domain. A domain brings its words, each with a function,
and dialekt decides what combining them means. Before any other spec is written in it, it has to run its own: a
language that can't say what it does itself isn't ready to say it about something else.

Task: [loom#762](https://github.com/tunnel49/loom/issues/762), part of
[loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

dialekt becomes a Go package that runs a specification as Go tests. Its first specification is the one in this change.
No other spec changes, and today's spec runner stays as it is.

## Capabilities

### New Capabilities

- `dialekt`: how a specification is read, what a step in it means, and when a scenario passes.

### Modified Capabilities

None.

## Two domains

The scenarios need two domains. **The box vocabulary** is the example that most of them run, and the first scenario of
the spec shows its whole text. In it, a box is on the last place that it was put on, and holds the balls put in it. The
person who drops a ball brings that ball into being.

**dialekt's own domain** is what the scenarios themselves are written in:

```text
Kinds
  vocabulary: the box vocabulary, text <text>
  feature: text <text>, OpenSpec text <text>
  cause: the unknown word | the unknown thing | the taken name | the missing check | the stray line
  mistake: line <number>, word <text>, cause <cause>
Actions
  <feature> is run with <vocabulary>
  <vocabulary> is read
Checks
  <vocabulary> [is | isn't] refused
  <feature> [is | isn't] refused
  <feature> [passes | doesn't pass]
  <feature> runs <number> steps
  <feature> has <number> mistakes
  the scenario <text> [passes | doesn't pass]
  the scenario <text> fails at line <number>
  <feature> [has | doesn't have] <new mistake>
```

Its cause of a mistake is one of five:

- **the unknown word:** no pattern fits. The word is the first one that didn't fit.
- **the unknown thing:** the step points at a thing that isn't there. The word is the variable with its marker, "it", or the kind.
- **the taken name:** the variable was already given.
- **the missing check:** the scenario checks nothing.
- **the stray line:** a line that isn't a step, or a form that dialekt doesn't have yet.

`has <new mistake>` takes the next mistake that no step has taken yet, in the order of their lines.

## How a step is written

- A variable is `$` and a name, a string stands in double quotes, and a number is a whole number. The marker `$` stands
  in one place in the code, since it may change.
- "a box" introduces, with "an" before a vowel, and "the box" points. Properties follow "with", and are divided by a
  comma or "and": `a ball $red with weight 3 and label "Heavy"`.
- What every kind can do without a pattern: be introduced by a step of its own, and have a property checked, as in
  `the weight of the ball $red is 3`.
- Clauses clash when any text fits both, also through a fixed thing, a number or a property. The check therefore compares
  what the patterns allow, not example sentences.

## Limits to hold to

- Gherkin's own parser, `github.com/cucumber/gherkin/go/v42`, reads features. Only the part that reads a file knows it,
  so that another form can take its place.
- Gherkin takes an unknown first line of a scenario for a description, and says nothing. dialekt therefore refuses a
  description under a scenario or a background.
- A vocabulary is plain text, and a specification can be checked against it without running any function of the domain.
- dialekt passes on what a domain's function gives back for a thing and never looks into it. A function never sees the
  name of a variable.
- Each scenario runs as a Go test of its own, and its domain gets that test. What a function starts can then be stopped
  when the scenario ends, with Go's own clean-up.
- The test of this spec reads it through `Load` in `internal/specrun`, which finds it in this change and, once that is
  archived, in `openspec/specs/dialekt/`.

## Impact

- A new package in `internal/`. The factory builds it.
- By hand, before the build: Gherkin's parser in `go.mod`, with a first import, since the agent has no network. That is
  the branch [add-the-gherkin-parser](https://github.com/tunnel49/loom/tree/add-the-gherkin-parser).
- No workflow changes. ci already runs every test that reads a spec through `internal/specrun`.
- Not in this change: "every", comparing amounts, time, decimals, tables and outlines, and several vocabularies in one
  specification. They are dialekt's backlog.
