# Tasks

The test list, from the scenarios of the spec, in the order they will be taken.

## 1. A domain brings a vocabulary

- [ ] 1.1 Scenario "The vocabulary that the examples use"

## 2. A step points at a thing by its name

- [ ] 2.1 Scenario "Two things of one kind"
- [ ] 2.2 Scenario "A name that no step has given"
- [ ] 2.3 Scenario "The name of a thing of another kind"
- [ ] 2.4 Scenario "A name is given once"
- [ ] 2.5 Scenario "A thing can't be pointed at without its name"

## 3. A check that isn't so fails its scenario

- [ ] 3.1 Scenario "A check that isn't so"
- [ ] 3.2 Scenario "The opposite wording of what is so"
- [ ] 3.3 Scenario "The value of a property"

## 4. A block under a step is YAML

- [ ] 4.1 Scenario "A text of several lines"
- [ ] 4.2 Scenario "Data is compared by what it holds"
- [ ] 4.3 Scenario "Data where the pattern asks for a text, and a text where it asks for data"
- [ ] 4.4 Scenario "A block that isn't one YAML document"

## 5. A step can find a thing

- [ ] 5.1 Scenario "What a step finds can be pointed at afterwards"
- [ ] 5.2 Scenario "There is none, or there is one"

## 6. A step has exactly one meaning

- [ ] 6.1 Scenario "A pattern overlaps with a longer one"
- [ ] 6.2 Scenario "An action and a check in the same words"
- [ ] 6.3 Scenario "Two kinds share a fixed thing"
- [ ] 6.4 Scenario "A kind that isn't there, and one that is there twice"
- [ ] 6.5 Scenario "Nothing runs with a refused vocabulary"
- [ ] 6.6 Scenario "A word that isn't known"
- [ ] 6.7 Scenario "A thing of the wrong kind"
- [ ] 6.8 Scenario "The keyword doesn't change what a step does"
- [ ] 6.9 Scenario "A name, a string and a word are never taken for each other"
- [ ] 6.10 Scenario "A name can be the same as a word of the vocabulary"

## 7. Nothing is passed over

- [ ] 7.1 Scenario "One mistake stops everything"
- [ ] 7.2 Scenario "Every mistake is named"
- [ ] 7.3 Scenario "A line that isn't a step"
- [ ] 7.4 Scenario "A misspelled keyword on the first line"
- [ ] 7.5 Scenario "A scenario that checks nothing"
- [ ] 7.6 Scenario "What dialekt can't do yet is refused"

## 8. Every scenario runs on its own

- [ ] 8.1 Scenario "A scenario begins from nothing"
- [ ] 8.2 Scenario "A name belongs to its scenario"
- [ ] 8.3 Scenario "The background comes first in every scenario"
- [ ] 8.4 Scenario "It stops at the first failure"

## 9. An OpenSpec specification runs as it stands

- [ ] 9.1 Scenario "The scenarios of every requirement are run"
- [ ] 9.2 Scenario "A mistake keeps its line"

## 10. What dialekt can't notice about itself

Ordinary Go tests, not written in dialekt: a dialekt that ignores a failing check would pass its own specification.

- [ ] 10.1 A check that isn't so fails the Go test of its scenario, and so does a property with another value
- [ ] 10.2 A check in its opposite wording that is so fails the Go test of its scenario
- [ ] 10.3 No step runs after the first failure
- [ ] 10.4 Vocabularies that clash and ones that don't, a case for each way in which two clauses can meet: a longer pattern, a fixed thing, a number, a property, a check and an action

## 11. Documentation

- [ ] 11.1 Where `README.md` or `docs/` list the parts of the code, dialekt is there with a link to `openspec/specs/dialekt/spec.md`
