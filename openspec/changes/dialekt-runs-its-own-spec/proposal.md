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

dialekt becomes a Go package that runs a specification as Go tests. A small vocabulary for data comes with it. Its first
specification is the one in this change. No other spec changes, and today's spec runner stays as it is.

## Capabilities

### New Capabilities

- `dialekt`: how a specification is read, what a step in it means, and when a scenario passes.

### Modified Capabilities

None.

## The vocabularies

The scenarios need two domains. **dialekt's own** is the one that they are written in, and its things are what dialekt
is about: specifications, vocabularies, steps and mistakes.

```text
Kinds
  vocabulary: the lamp vocabulary, the room vocabulary, the data vocabulary, name <str>, version <str>, text <str>
  specification: text <str>, OpenSpec text <str>
  cause: the unknown word | the unknown name | the wrong kind | the taken name | the missing check | the stray line | the unreadable block | the unknown vocabulary | the unknown kind | the clash
  mistake: line <int>, word <str>, cause <cause>
Actions
  <vocabulary> is checked
  <specification> is read
  <specification> is run
Checks
  <vocabulary> [is | isn't] sound
  <specification> [is | isn't] refused
  <specification> [passes | doesn't pass]
  <specification> runs <int> steps
  <specification> has <int> mistakes
  the scenario <str> passes
  the scenario <str> fails at line <int>
  the scenario <str> stops at line <int> with <str>
  <specification> has <new mistake>
```

This vocabulary is `dialekt v0`. dialekt's specification also uses **the data vocabulary, `data v0`**, which is the one
that other specifications will compare values with:

```text
Checks
  <value> [equals | doesn't equal] <value>
  <value> [equals | doesn't equal]: <value>
```

Two values are equal when they hold the same, piece by piece. An int and a float are compared as numbers, so `40` equals
`40.0`. When a number meets a text inside a seq or a map, the function gives an error. This vocabulary is a package of
its own beside dialekt, and this change needs nothing more in it.

**The lamp vocabulary, `lamps v0`, and the room vocabulary, `rooms v0`,** are only examples, since the specifications
inside the scenarios have to be about something. The first scenario shows their whole text. A lamp is lit once it has
been switched on, and a room has the lamps that it got. A lamp that got lost can't be read or switched on. A
specification that is read finds the lamp, room and data vocabularies, and those that the scenario has introduced with a
name.

In dialekt's own domain, the cause of a mistake is one of ten:

- **the unknown word:** no pattern fits. The word is the first one that didn't fit.
- **the unknown name:** nobody gave that name. The word is the name with its marker. If a step with a mistake may have
  given it, only that step is named.
- **the wrong kind:** the clause exists, but not for a thing of this kind or a value of this type. The word is the name
  with its marker, or the value.
- **the taken name:** the name was already given in this scenario, or the vocabulary is already on the list.
- **the missing check:** the scenario checks nothing.
- **the stray line:** a line that isn't a step, a line of the list that isn't a name and a version, a second list, or a
  form that dialekt doesn't have yet.
- **the unreadable block:** a block that isn't one YAML document, a table that can't be read, a step above one of them
  that doesn't end in `:`, or a step that ends so with nothing under it. The line is that of its step.
- **the unknown vocabulary:** there is none with that name, or not in that version. The word is the name or the version.
- **the unknown kind:** a vocabulary on the list uses a kind that none of them brings. The word is the kind.
- **the clash:** the vocabularies on the list can't be used together. The line of this and of the unknown kind is that
  of `Uses:`, and the message names both sides.

"Fails at line" is for a check that isn't so, or a thing that isn't found. "Stops at line" is for an error, and the text
is the whole of what the failure says after the step.

`has <new mistake>` takes the next mistake that no step has taken yet, in the order of their lines.

## Which words a specification uses

```text
Feature: lamps
  Uses:
    lamps v0
    rooms v0

  Scenario: two lamps
    Given a lamp $A
    And a lamp $B
    When $A is switched on
    Then $A is lit
    And $B isn't lit
```

- In a feature the list stands above the first scenario, in a `spec.md` under `## Purpose`, where archiving keeps it.
- The version is that of the language, and it is written as Kubernetes writes its own: `v0`, `v1alpha1`, `v1beta1`,
  `v1`. It says how much may change. dialekt only looks for that name with that version, and draws no conclusion from
  it.
- The release of a vocabulary from another repository is pinned in `go.mod`, with its hash in `go.sum`. One release can
  bring several versions, as Go packages of their own, so specifications can move one at a time.
- A vocabulary of the same repository isn't pinned: it changes together with the specifications that use it.
- A new sentence in a vocabulary can never change what a specification means. At most it clashes, and that is told.

## How a step is written

- A name is `$` and letters or digits. The marker `$` stands in one place in the code, since it may change.
- The types of values are YAML's, as the package that Loom already uses reads them: `<str>`, `<int>`, `<float>`,
  `<bool>`, `<seq>`, `<map>`. `09:30` is a str, and `2026-12-26` without quotes is a date, which only `<value>` takes.
  On the step's line a str stands in double quotes, so that it can't be taken for a word of the pattern.
- `<number>` takes an int or a float. So `<number> is greater than <number>` would be one pattern with one function. A
  function always gets the type that its pattern names, and for `<number>` that is one Go type, whatever was written.
  With an `<int>` and a `<number>` it gets two types, which Go won't compare or add. `<value>` takes any type and
  changes nothing.
- dialekt has no relation of its own between values, not even "equals". That is a word of the data vocabulary.
  "Equals" between a text and a number is refused before anything runs, in both wordings, since every `<value>` of
  one pattern takes the same type.
- "a lamp $A" introduces, with "an" before a vowel, and `$A` alone points. "The lamp $A" is refused, so there is one way
  to write it. A thing that no later step needs can go without a name. Properties follow "with", and are divided by a
  comma or "and": `a lamp $A with watts 40 and label "Desk"`.
- A step with a block or a table under it ends in `:`, and no other step does. The colon belongs to the pattern, as in
  `<value> equals: <value>`. So `<sign> says <str>` and `<sign> says: <str>` are two patterns, each with a function of
  its own. A colon has no other use, neither in a pattern nor in a step. In a string, a block or a cell it is ordinary
  text.
- Giving a property exists in both forms: `with label "Desk"` and `with label:`.
- A block has no label. A text of several lines begins with a line `|`, and the text stands indented under it. What the
  domain gets is the value, not how it was written.
- A table stands directly under its step, without a block around it. Our own specifications always write the line of
  dashes under the names, and dialekt reads a table without it too.
- A name can also hold a value. `the panel <str> is rendered as <new seq>` gives one a name, as in `is rendered as $t`.
  Then `$t equals "apa"` and `$t equals $apa` are both `<value> equals <value>`, with one function that gets the values
  and never learns which way they were written.
- A seq or a map is written out only in a block, so a `<seq>` on the line takes a name. If a function gives a value of
  another type than its pattern promises, the step fails.
- A property of a thing can stand wherever a value of its type can: `the watts of $A equals 40`, or `the watts of $A` in
  any other pattern. Nothing has to be written in a vocabulary for that. A property whose type is a kind stands where
  such a thing can.
- What every kind can do without a pattern is to be introduced, by a step of its own.
- Clauses clash when any text fits both, also through a fixed thing, a number or a property. The check therefore
  compares what the patterns allow, not example sentences. A name fits a place for any kind or type, and so does a
  property, so `<lamp> is ready` and `<room> is ready` clash. So do `<str> equals <str>` and `<int> equals <int>`, which
  is what `<value>` is for.

## Limits to hold to

- Gherkin's own parser, `github.com/cucumber/gherkin/go/v43`, reads features. Only the part that reads a file knows it,
  so that another form can take its place.
- Gherkin takes an unknown first line of a scenario for a description, and says nothing. dialekt therefore refuses a
  description under a scenario or a background.
- A vocabulary is plain text. Reading a specification takes the vocabularies that there are, each as a name, a version
  and that text, and needs none of their functions. So a specification can be checked against words that nobody has
  built yet.
- The function behind a check gives back its answer and an error, apart from each other. dialekt looks at the error
  first, so that "isn't lit" never passes because the lamp couldn't be read. The function behind an action gives back an
  error too, and so does the one that reads a property. dialekt's own functions follow this as well: "the scenario …
  passes" is an error when no such scenario ran.
- dialekt passes on what a domain's function gives back for a thing and never looks into it. A function never sees the
  name that the specification gave a thing.
- Each scenario runs as a Go test of its own, and its domain gets that test. What a function starts can then be stopped
  when the scenario ends, with Go's own clean-up.
- The test of this spec reads it through `Load` in `internal/specrun`, which finds it in this change and, once that is
  archived, in `openspec/specs/dialekt/`. For a spec that only a change has, `Load` leaves out the Purpose today. It has
  to keep it, since the list stands there.

## Impact

- New packages in `internal/`, for dialekt and for the data vocabulary. The factory builds it. YAML is read with the
  package that Loom already uses.
- By hand, before the build: Gherkin's parser in `go.mod`, with a first import, since the agent has no network. That is
  [PR 767](https://github.com/tunnel49/loom/pull/767).
- No workflow changes. ci already runs every test that reads a spec through `internal/specrun`.
- Not in this change: a vocabulary under another name (`grafana v1alpha1 as dashboards`, then "on dashboards: …"),
  pointing at the last thing without its name ("the lamp", "it"), "every", "greater than", time and outlines. They are
  dialekt's backlog.
