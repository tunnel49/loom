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

## 5. A block under a step is YAML

- [ ] 5.1 Scenario "A text of several lines"
- [ ] 5.2 Scenario "Data is compared by what it holds"
- [ ] 5.3 Scenario "Data where the pattern asks for a text, and a text where it asks for data"
- [ ] 5.4 Scenario "A block that isn't one YAML document"
- [ ] 5.5 Scenario "A colon announces a block"
- [ ] 5.6 Scenario "A sentence with a block is another sentence"

## 6. A table under a step is a list

- [ ] 6.1 Scenario "The same list, written in three ways"
- [ ] 6.2 Scenario "Names without rows are an empty list"
- [ ] 6.3 Scenario "A table that can't be read"

## 7. A step can find a thing

- [ ] 7.1 Scenario "What a step finds can be pointed at afterwards"
- [ ] 7.2 Scenario "There is none, or there is one"

## 8. A step has exactly one meaning

- [ ] 8.1 Scenario "A pattern overlaps with a longer one"
- [ ] 8.2 Scenario "An action and a check in the same words"
- [ ] 8.3 Scenario "Two kinds in the same words"
- [ ] 8.4 Scenario "A colon in a pattern"
- [ ] 8.5 Scenario "Two kinds share a fixed thing"
- [ ] 8.6 Scenario "A kind that isn't there, and one that is there twice"
- [ ] 8.7 Scenario "A word that isn't known"
- [ ] 8.8 Scenario "The keyword doesn't change what a step does"
- [ ] 8.9 Scenario "A name, a string and a word are never taken for each other"
- [ ] 8.10 Scenario "A name can be the same as a word of the vocabulary"

## 9. Nothing is passed over

- [ ] 9.1 Scenario "One mistake stops everything"
- [ ] 9.2 Scenario "Every mistake is named"
- [ ] 9.3 Scenario "A line that isn't a step"
- [ ] 9.4 Scenario "A misspelled keyword on the first line"
- [ ] 9.5 Scenario "A scenario that checks nothing"
- [ ] 9.6 Scenario "What dialekt can't do yet is refused"

## 10. Every scenario runs on its own

- [ ] 10.1 Scenario "A scenario begins from nothing"
- [ ] 10.2 Scenario "A name belongs to its scenario"
- [ ] 10.3 Scenario "The background comes first in every scenario"
- [ ] 10.4 Scenario "It stops at the first failure"

## 11. An OpenSpec specification runs as it stands

- [ ] 11.1 Scenario "The scenarios of every requirement are run"
- [ ] 11.2 Scenario "A table stands under its bullet"
- [ ] 11.3 Scenario "A mistake keeps its line"

## 12. What dialekt can't notice about itself

Ordinary Go tests, not written in dialekt: a dialekt that ignores a failing check would pass its own specification.

- [ ] 12.1 A check that isn't so fails the Go test of its scenario, and so does a property with another value
- [ ] 12.2 A check in its opposite wording that is so fails the Go test of its scenario
- [ ] 12.3 No step runs after the first failure
- [ ] 12.4 Vocabularies that clash and ones that don't, a case for each way in which two clauses can meet: a longer pattern, a fixed thing, a number, a property, a check and an action, two kinds in the same words
- [ ] 12.5 `Load` in `internal/specrun` keeps the Purpose of a spec that only a change has

## 13. Documentation

- [ ] 13.1 Where `README.md` or `docs/` list the parts of the code, dialekt is there with a link to `openspec/specs/dialekt/spec.md`
