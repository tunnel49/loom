# Tasks

The test list, from the scenarios of the spec, in the order they will be taken.

## 1. A domain brings a vocabulary

- [ ] 1.1 Scenario "The vocabularies that the examples use"

## 2. A specification names its vocabularies

- [ ] 2.1 Scenario "Two vocabularies in one specification"
- [ ] 2.2 Scenario "A sentence from a vocabulary that isn't listed"
- [ ] 2.3 Scenario "Nothing is listed"
- [ ] 2.4 Scenario "Two vocabularies with the same sentence"
- [ ] 2.5 Scenario "A kind from a vocabulary that isn't listed"
- [ ] 2.6 Scenario "A vocabulary or a version that isn't there"
- [ ] 2.7 Scenario "Two specifications use two versions"
- [ ] 2.8 Scenario "One specification uses two versions"
- [ ] 2.9 Scenario "A line that isn't a name and a version"
- [ ] 2.10 Scenario "The list ends at a blank line"
- [ ] 2.11 Scenario "A second list"

## 3. A step points at a thing by its name

- [ ] 3.1 Scenario "Two things of one kind"
- [ ] 3.2 Scenario "A name that no step has given"
- [ ] 3.3 Scenario "A thing of the wrong kind"
- [ ] 3.4 Scenario "A name is given once"
- [ ] 3.5 Scenario "Nothing but the name points at a thing"

## 4. A check that isn't so fails its scenario

- [ ] 4.1 Scenario "A check that isn't so"
- [ ] 4.2 Scenario "The opposite wording of what is so"

## 5. An error is never an answer

- [ ] 5.1 Scenario "A check that can't be answered"
- [ ] 5.2 Scenario "Looking for a thing that can't be read"
- [ ] 5.3 Scenario "A property that can't be read"
- [ ] 5.4 Scenario "An action that can't be done"

## 6. A value is written out, or held by a name or a thing

- [ ] 6.1 Scenario "A value written out, and a name that holds it"
- [ ] 6.2 Scenario "The value of a property"
- [ ] 6.3 Scenario "A property that two kinds have"

## 7. A pattern says which types it takes

- [ ] 7.1 Scenario "Two values of different types"
- [ ] 7.2 Scenario "A name or a property of another type"
- [ ] 7.3 Scenario "A value of another type"
- [ ] 7.4 Scenario "A whole number and a decimal"
- [ ] 7.5 Scenario "A block of another type"
- [ ] 7.6 Scenario "The types inside a table"
- [ ] 7.7 Scenario "Two types in the same words"

## 8. A value is YAML, wherever it stands

- [ ] 8.1 Scenario "The same value on the line and in a block"
- [ ] 8.2 Scenario "A text of several lines"
- [ ] 8.3 Scenario "Data is compared by what it holds"
- [ ] 8.4 Scenario "A block that isn't one YAML document"
- [ ] 8.5 Scenario "A colon announces a block"
- [ ] 8.6 Scenario "A sentence with a block is another sentence"

## 9. A table under a step is a list

- [ ] 9.1 Scenario "The same list, written in three ways"
- [ ] 9.2 Scenario "Names without rows are an empty list"
- [ ] 9.3 Scenario "A table that can't be read"

## 10. A step can find a thing

- [ ] 10.1 Scenario "What a step finds can be pointed at afterwards"
- [ ] 10.2 Scenario "There is none, or there is one"

## 11. A step has exactly one meaning

- [ ] 11.1 Scenario "A pattern overlaps with a longer one"
- [ ] 11.2 Scenario "A property and a pattern in the same words"
- [ ] 11.3 Scenario "An action and a check in the same words"
- [ ] 11.4 Scenario "Two kinds in the same words"
- [ ] 11.5 Scenario "A colon in a pattern"
- [ ] 11.6 Scenario "Two kinds share a fixed thing"
- [ ] 11.7 Scenario "A kind that isn't there, and one that is there twice"
- [ ] 11.8 Scenario "A word that isn't known"
- [ ] 11.9 Scenario "The keyword doesn't change what a step does"
- [ ] 11.10 Scenario "A name, a string and a word are never taken for each other"
- [ ] 11.11 Scenario "A name can be the same as a word of the vocabulary"

## 12. Nothing is passed over

- [ ] 12.1 Scenario "One mistake stops everything"
- [ ] 12.2 Scenario "Every mistake is named"
- [ ] 12.3 Scenario "A line that isn't a step"
- [ ] 12.4 Scenario "A misspelled keyword on the first line"
- [ ] 12.5 Scenario "A scenario that checks nothing"
- [ ] 12.6 Scenario "What dialekt can't do yet is refused"

## 13. Every scenario runs on its own

- [ ] 13.1 Scenario "A scenario begins from nothing"
- [ ] 13.2 Scenario "A name belongs to its scenario"
- [ ] 13.3 Scenario "The background comes first in every scenario"
- [ ] 13.4 Scenario "It stops at the first failure"

## 14. An OpenSpec specification runs as it stands

- [ ] 14.1 Scenario "The scenarios of every requirement are run"
- [ ] 14.2 Scenario "A table stands under its bullet"
- [ ] 14.3 Scenario "A mistake keeps its line"

## 15. What dialekt can't notice about itself

Ordinary Go tests, not written in dialekt: a dialekt that ignores a failing check would pass its own specification.

- [ ] 15.1 A check that isn't so fails the Go test of its scenario
- [ ] 15.2 A check in its opposite wording that is so fails the Go test of its scenario
- [ ] 15.3 No step runs after the first failure
- [ ] 15.4 Vocabularies that clash and ones that don't, a case for each way in which two clauses can meet: a longer pattern, a fixed thing, a number, a property, a check and an action, two kinds or two types in the same words
- [ ] 15.5 A function gets the type that its pattern names: one Go type for `<number>`, also when an int is written, and the written type for `<value>`
- [ ] 15.6 `Load` in `internal/specrun` keeps the Purpose of a spec that only a change has

## 16. Documentation

- [ ] 16.1 Where `README.md` or `docs/` list the parts of the code, dialekt is there with a link to `openspec/specs/dialekt/spec.md`
