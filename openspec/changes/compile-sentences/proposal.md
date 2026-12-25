## Why

Our specifications are to be written in a language of their own: sentences that a person reads and approves, and that run as they
are. Its job is to preserve meaning while saying as much as possible with few words. What we have is a list of whole sentences,
each with a function of its own. Every new combination needs a new sentence and new code, and a sentence that nobody defined is
found only while the scenarios run.

This is the first part of a proof of concept, which is thrown away afterwards. It has to show that few words can be combined to
say much, and that every sentence has exactly one meaning, which is checked before anything runs.

Task: [loom#762](https://github.com/tunnel49/loom/issues/762), part of [loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

- A word is a phrase and a function. It is a thing ("the pull request for {task}"), or something that is set up, done or checked. Words
  combine: what is said about a thing works for every way to point at one.
- A specification in Gherkin compiles to calls of those functions, which can be shown as text.
- A specification that the words can't say, or that can be read in two ways, is refused as a whole before anything runs, with the
  line and the reason of each mistake.
- The calls run in order, and a failure is reported on its sentence.

## Capabilities

### New Capabilities

- `specification-language`: words, how sentences compile to calls, what is refused, and how the calls run.

### Modified Capabilities

None.

## Impact

- New code in a package of its own under `internal/`. Nothing in the factory uses it, and `internal/specrun` and the specs that run
  today stay as they are.
- The compiler knows nothing about the factory or about any other subject. A test hands it the words it uses. The tests here have a few
  words made up for them, and don't use the language to test itself.
- A phrase holds no logic: it names a function, and what the function takes decides what fits where. A value is text in backticks.
- Sentences are read with Gherkin's own parser, `github.com/cucumber/gherkin/go/v42`, and its
  `github.com/cucumber/messages/go/v34`. Both are in `go.mod` through the package `internal/language` before this is built, since the
  factory's agent can't fetch it. No other new module is needed.
- The parser takes free text below a scenario's name for its description, so a misspelled first step is no error to it. That is why
  "A line that isn't a sentence" has a case of its own for it.
- Left out: tables, examples, `Background`, words that leave out a value, and specifications in OpenSpec's Markdown.
