## Purpose

A proof of concept of the language that specifications are written in: human sentences, made of words, that compile to calls of
functions and run.

## ADDED Requirements

### Requirement: Sentences compile to calls
The language SHALL compile each sentence of a specification to one call of the function whose phrase it matches, with the values in
backticks as text, and SHALL compile without running any function. The calls SHALL be readable as text that shows for each sentence
whether it sets up, does or checks something, the function's name and its values. A step written with `And` SHALL be of the same kind
as the step before it.

#### Scenario: A sentence with values
- **GIVEN** a word that sets something up, with the phrase `the Task {task}` and the function `Task`
- **WHEN** a specification with the step ``Given the Task `Count words` `` is compiled
- **THEN** the step is shown as `given Task("Count words")`
- **AND** the function has not run

#### Scenario: A sentence that goes on with And
- **WHEN** a specification has a `Then` step and after it an `And` step
- **THEN** both are compiled as checks

#### Scenario: A block of text
- **WHEN** a step ends in a colon and has a block of text below it, and the word's phrase ends in a colon too
- **THEN** the block is the last value of the call, with its lines unchanged

### Requirement: Words combine
A word SHALL be able to stand for a thing, which its function gives. Where a phrase has a place for a thing, any word that gives that
kind of thing SHALL fit, also one that has things in it itself. A word SHALL fit there without a change to any other word.

#### Scenario: A thing in a sentence
- **GIVEN** the thing `the pull request for {task}` and the check `{pull request} touches {place}`
- **WHEN** the step ``Then the pull request for `Count words` touches `the checks` `` is compiled
- **THEN** it is shown as `then Touches(PullRequest("Count words"), "the checks")`

#### Scenario: Another way to point at the same thing
- **GIVEN** the same words, and the thing `the last pull request`
- **WHEN** the step ``Then the last pull request touches `the checks` `` is compiled
- **THEN** it is shown as `then Touches(LastPullRequest(), "the checks")`

#### Scenario: A thing of another kind
- **GIVEN** the same words, and the thing `the reviewer {name}`, which isn't a pull request
- **WHEN** the step ``Then the reviewer `Ada` touches `the checks` `` is compiled
- **THEN** the specification is refused, with the step's line

### Requirement: A specification that can't be said is refused
The language SHALL refuse a whole specification, and run nothing of it, unless every sentence has exactly one reading. It SHALL name
every sentence that doesn't, with its line and the reason. A specification that Gherkin's parser refuses SHALL be refused with the
parser's own message.

#### Scenario: A sentence that no word says
- **WHEN** the second scenario of a specification has the step `Then the moon is full`, which no word says, and everything else
  compiles
- **THEN** the specification is refused with that step's line, and the reason names `the moon is full`
- **AND** nothing of the first scenario has run

#### Scenario: Two mistakes
- **WHEN** two steps of a specification can't be said
- **THEN** both are named, each with its line

#### Scenario: A word in the wrong place
- **WHEN** a check is written as a `Given` step
- **THEN** the specification is refused with that step's line, and the reason says that it is a check

#### Scenario: A sentence with two readings
- **WHEN** a sentence can be read as two different calls
- **THEN** the specification is refused with that step's line, and the reason shows both calls

#### Scenario: A line that isn't a sentence
- **WHEN** a scenario has a line that isn't a step, between its steps or before the first one
- **THEN** the specification is refused, with a reason that shows the line

#### Scenario: A scenario that checks nothing
- **WHEN** a scenario has no `Then` step
- **THEN** the specification is refused, and the reason names the scenario

#### Scenario: Gherkin that the language doesn't have
- **WHEN** a specification has a `Background`, a `Rule`, a table or a scenario with examples
- **THEN** the specification is refused with its line, and the reason names what the language doesn't have

### Requirement: A word fits its function
The language SHALL refuse to compile with a word that doesn't fit its function: when the phrase has another number of places than the
function takes values, or when the function of a check doesn't say whether it holds. The reason SHALL name the phrase and the function.

#### Scenario: A phrase with a place too many
- **GIVEN** the check `{pull request} touches {place} and {place}`, whose function takes a pull request and one place
- **WHEN** a specification that doesn't use that word is compiled
- **THEN** it is refused, and the reason names the phrase and the function

#### Scenario: A check that says nothing
- **GIVEN** a check whose function only gives an error or none
- **WHEN** a specification is compiled
- **THEN** it is refused, and the reason names the phrase and the function

### Requirement: The calls run in order
The language SHALL run each scenario as a test named by the scenario, on a state of its own, and its calls in the order of its sentences.
A scenario SHALL fail at the first call whose function fails or whose check doesn't hold. The failure SHALL show the sentence, its line and
the function's own message, and later calls SHALL NOT run.

#### Scenario: Every check holds
- **WHEN** a specification whose checks all hold is run
- **THEN** each scenario passes, and its functions have run in the order of its sentences

#### Scenario: A check that doesn't hold
- **WHEN** the first of two checks doesn't hold
- **THEN** the scenario fails with that sentence and its line
- **AND** the second check has not run

#### Scenario: A function that fails
- **WHEN** a step's function fails with `no room left`
- **THEN** the scenario fails with that sentence, its line and `no room left`
- **AND** no later step has run

#### Scenario: Two scenarios
- **WHEN** a scenario sets up something, and the next one checks that it isn't there
- **THEN** both pass

### Requirement: A negative is about something that is there
A check SHALL be able to have a second phrase, which says that it doesn't hold. A sentence with that phrase SHALL fail when the check
holds, and also when a thing in it can't be found or the function fails.

#### Scenario: A negative that is true
- **GIVEN** the check `{pull request} touches {place}` and its negative `{pull request} doesn't touch {place}`
- **WHEN** a pull request changes other files only, and a scenario says that it doesn't touch `the checks`
- **THEN** the scenario passes

#### Scenario: A negative that isn't true
- **WHEN** the pull request changes the checks, and a scenario says that it doesn't touch `the checks`
- **THEN** the scenario fails with that sentence

#### Scenario: A negative about nothing
- **WHEN** there is no pull request, and a scenario says that it doesn't touch `the checks`
- **THEN** the scenario fails, and the message says that there is no pull request
