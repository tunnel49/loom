# Tasks

The test list, from the scenarios of the spec, in the order they will be taken.

## 1. A domain brings a vocabulary

- [ ] 1.1 Scenario "The vocabulary that most scenarios here use"

## 2. A step points at a thing in two ways

- [ ] 2.1 Scenario "A thing is pointed at by its name"
- [ ] 2.2 Scenario "Without a name it is the last thing on the stack"
- [ ] 2.3 Scenario "The last thing on the stack is of another kind"
- [ ] 2.4 Scenario "Mentioning or checking a thing doesn't put it on the stack"
- [ ] 2.5 Scenario "'It' is the last thing on the stack, of any kind that the pattern lists"
- [ ] 2.6 Scenario "'It' is of a kind that the pattern doesn't list"
- [ ] 2.7 Scenario "A name that no step has given"
- [ ] 2.8 Scenario "A name is given once"

## 3. A check that isn't so fails its scenario

- [ ] 3.1 Scenario "A fact that isn't so fails"
- [ ] 3.2 Scenario "A negative that isn't so fails"
- [ ] 3.3 Scenario "The value of a property"
- [ ] 3.4 Scenario "A block is the last text of its step, exactly as it stands"

## 4. A step can find a thing

- [ ] 4.1 Scenario "What a step finds can be spoken of afterwards"
- [ ] 4.2 Scenario "Finding nothing"

## 5. A step has exactly one meaning

- [ ] 5.1 Scenario "A word that isn't known"
- [ ] 5.2 Scenario "A thing of the wrong kind"
- [ ] 5.3 Scenario "The keyword doesn't change what a step does"
- [ ] 5.4 Scenario "Two clauses of different length that overlap"
- [ ] 5.5 Scenario "What is done and what is true need different words"
- [ ] 5.6 Scenario "A variable, a string and a word are never taken for each other"
- [ ] 5.7 Scenario "A variable can be called like a word of the vocabulary"
- [ ] 5.8 Scenario "A vocabulary with a kind that isn't there"
- [ ] 5.9 Scenario "Words that clash"
- [ ] 5.10 Scenario "A kind that is defined twice"

## 6. Nothing is passed over

- [ ] 6.1 Scenario "One mistake stops everything"
- [ ] 6.2 Scenario "Every mistake is named"
- [ ] 6.3 Scenario "A line that isn't a step"
- [ ] 6.4 Scenario "A misspelled keyword on the first line"
- [ ] 6.5 Scenario "A scenario that checks nothing"
- [ ] 6.6 Scenario "What dialekt can't do yet is refused"

## 7. Every scenario runs on its own

- [ ] 7.1 Scenario "It stops at the first failure"
- [ ] 7.2 Scenario "Each scenario begins from nothing"
- [ ] 7.3 Scenario "A name belongs to its scenario"
- [ ] 7.4 Scenario "A background begins every scenario"
- [ ] 7.5 Scenario "Something new can come into being in what somebody does"

## 8. An OpenSpec specification runs as it stands

- [ ] 8.1 Scenario "The scenarios of every requirement are run"
- [ ] 8.2 Scenario "A mistake in an OpenSpec specification keeps its line"

## 9. What dialekt can't notice about itself

Ordinary Go tests, not written in dialekt: a dialekt that ignores a failing check would pass its own specification.

- [ ] 9.1 A check that isn't so fails the Go test of its scenario, and so does a property with another value
- [ ] 9.2 A check in its opposite wording that is so fails the Go test of its scenario
- [ ] 9.3 No step runs after the first failure
- [ ] 9.4 Vocabularies that clash and ones that don't, a case for each way in which two clauses can meet: a longer pattern, a fixed thing, a number, a property, a check and an action

## 10. Documentation

- [ ] 10.1 Where `README.md` or `docs/` list the parts of the code, dialekt is there with a link to `openspec/specs/dialekt/spec.md`
