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

The scenarios need two domains. **dialekt's own** is the one that they are written in, and its things are what dialekt is
about: specifications, vocabularies, steps and mistakes.

```text
Kinds
  vocabulary: the lamp vocabulary, text <text>
  specification: text <text>, OpenSpec text <text>
  cause: the unknown word | the unknown name | the taken name | the missing check | the stray line | the unreadable block
  mistake: line <number>, word <text>, cause <cause>
Actions
  <vocabulary> is read
  <specification> is read with <vocabulary>
  <specification> is run with <vocabulary>
Checks
  <vocabulary> [is | isn't] refused
  <specification> [is | isn't] refused
  <specification> [passes | doesn't pass]
  <specification> runs <number> steps
  <specification> has <number> mistakes
  the scenario <text> passes
  the scenario <text> fails at line <number>
  <specification> has <new mistake>
```

**The lamp vocabulary** is only an example, since the specifications inside the scenarios have to be about something. The
first scenario shows its whole text. A lamp is lit once it has been switched on, and a room has the lamps that it got.

In dialekt's own domain, the cause of a mistake is one of six:

- **the unknown word:** no pattern fits. The word is the first one that didn't fit.
- **the unknown name:** nobody gave that name, or a thing of another kind has it. The word is the name with its marker.
- **the taken name:** the name was already given in this scenario.
- **the missing check:** the scenario checks nothing.
- **the stray line:** a line that isn't a step, or a form that dialekt doesn't have yet.
- **the unreadable block:** a block that isn't one YAML document with a text, a list or a mapping,
  or a table that can't be read. The line is that of its step.

`has <new mistake>` takes the next mistake that no step has taken yet, in the order of their lines.

## How a step is written

- A name is `$` and letters or digits, a string stands in double quotes, and a number is a whole number. The marker `$`
  stands in one place in the code, since it may change.
- "a lamp $A" introduces, with "an" before a vowel, and "the lamp $A" points. A thing that no later step needs can go
  without a name. Properties follow "with", and are divided by a comma or "and": `a lamp $A with watts 40 and label "Desk"`.
- A block is YAML and has no label. Plain text in it is a YAML string: a line `|`, and the text indented under it. What
  the domain gets is the value, not how it was written.
- A table stands directly under its step, without a block around it. Our own specifications always write the line of
  dashes under the names, and dialekt reads a table without it too.
- What every kind can do without a pattern: be introduced by a step of its own, and have a property checked, as in
  `the watts of the lamp $A is 40`.
- Clauses clash when any text fits both, also through a fixed thing, a number or a property. The check therefore compares
  what the patterns allow, not example sentences.

## Limits to hold to

- Gherkin's own parser, `github.com/cucumber/gherkin/go/v43`, reads features. Only the part that reads a file knows it,
  so that another form can take its place.
- Gherkin takes an unknown first line of a scenario for a description, and says nothing. dialekt therefore refuses a
  description under a scenario or a background.
- A vocabulary is plain text, and a specification can be checked against it without running any function of the domain.
- dialekt passes on what a domain's function gives back for a thing and never looks into it. A function never sees the
  name that the specification gave a thing.
- Each scenario runs as a Go test of its own, and its domain gets that test. What a function starts can then be stopped
  when the scenario ends, with Go's own clean-up.
- The test of this spec reads it through `Load` in `internal/specrun`, which finds it in this change and, once that is
  archived, in `openspec/specs/dialekt/`.

## Impact

- A new package in `internal/`. The factory builds it. YAML is read with the package that Loom already uses.
- By hand, before the build: Gherkin's parser in `go.mod`, with a first import, since the agent has no network. That is
  [PR 767](https://github.com/tunnel49/loom/pull/767).
- No workflow changes. ci already runs every test that reads a spec through `internal/specrun`.
- Not in this change: pointing at the last thing without its name ("the lamp", "it"), "every", comparing amounts, time,
  decimals, outlines, and several vocabularies in one specification. They are dialekt's backlog.
