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
- [ ] 4.3 Scenario "The value of a property"
- [ ] 4.4 Scenario "A property that two kinds have"

## 5. A name can hold a value

- [ ] 5.1 Scenario "A value written out, and a name that holds it"
- [ ] 5.2 Scenario "A name that holds another type"
- [ ] 5.3 Scenario "Two types in the same words"

## 6. A value is YAML, wherever it stands

- [ ] 6.1 Scenario "The same value on the line and in a block"
- [ ] 6.2 Scenario "When two values are equal"
- [ ] 6.3 Scenario "A value of another type"
- [ ] 6.4 Scenario "A text of several lines"
- [ ] 6.5 Scenario "Data is compared by what it holds"
- [ ] 6.6 Scenario "A block of another type"
- [ ] 6.7 Scenario "A block that isn't one YAML document"
- [ ] 6.8 Scenario "A colon announces a block"
- [ ] 6.9 Scenario "A sentence with a block is another sentence"

## 7. A table under a step is a list

- [ ] 7.1 Scenario "The same list, written in three ways"
- [ ] 7.2 Scenario "Names without rows are an empty list"
- [ ] 7.3 Scenario "A table that can't be read"

## 8. A step can find a thing

- [ ] 8.1 Scenario "What a step finds can be pointed at afterwards"
- [ ] 8.2 Scenario "There is none, or there is one"

## 9. A step has exactly one meaning

- [ ] 9.1 Scenario "A pattern overlaps with a longer one"
- [ ] 9.2 Scenario "An action and a check in the same words"
- [ ] 9.3 Scenario "Two kinds in the same words"
- [ ] 9.4 Scenario "A colon in a pattern"
- [ ] 9.5 Scenario "Two kinds share a fixed thing"
- [ ] 9.6 Scenario "A kind that isn't there, and one that is there twice"
- [ ] 9.7 Scenario "A word that isn't known"
- [ ] 9.8 Scenario "The keyword doesn't change what a step does"
- [ ] 9.9 Scenario "A name, a string and a word are never taken for each other"
- [ ] 9.10 Scenario "A name can be the same as a word of the vocabulary"

## 10. Nothing is passed over

- [ ] 10.1 Scenario "One mistake stops everything"
- [ ] 10.2 Scenario "Every mistake is named"
- [ ] 10.3 Scenario "A line that isn't a step"
- [ ] 10.4 Scenario "A misspelled keyword on the first line"
- [ ] 10.5 Scenario "A scenario that checks nothing"
- [ ] 10.6 Scenario "What dialekt can't do yet is refused"

## 11. Every scenario runs on its own

- [ ] 11.1 Scenario "A scenario begins from nothing"
- [ ] 11.2 Scenario "A name belongs to its scenario"
- [ ] 11.3 Scenario "The background comes first in every scenario"
- [ ] 11.4 Scenario "It stops at the first failure"

## 12. An OpenSpec specification runs as it stands

- [ ] 12.1 Scenario "The scenarios of every requirement are run"
- [ ] 12.2 Scenario "A table stands under its bullet"
- [ ] 12.3 Scenario "A mistake keeps its line"

## 13. What dialekt can't notice about itself

Ordinary Go tests, not written in dialekt: a dialekt that ignores a failing check would pass its own specification.

- [ ] 13.1 A check that isn't so fails the Go test of its scenario, and so does a property with another value
- [ ] 13.2 A check in its opposite wording that is so fails the Go test of its scenario
- [ ] 13.3 No step runs after the first failure
- [ ] 13.4 Vocabularies that clash and ones that don't, a case for each way in which two clauses can meet: a longer pattern, a fixed thing, a number, a property, a check and an action, two kinds or two types in the same words
- [ ] 13.5 `Load` in `internal/specrun` keeps the Purpose of a spec that only a change has

## 14. Documentation

- [ ] 14.1 Where `README.md` or `docs/` list the parts of the code, dialekt is there with a link to `openspec/specs/dialekt/spec.md`
