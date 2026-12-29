# Tasks

## 1. What is heard (spec design-page)

- [x] 1.1 Scenario "A design with only a summary"
- [x] 1.2 Scenario "A whole design"
- [x] 1.3 Scenario "Parts that aren't heard"; also a sentence of which only punctuation is left, and italics that start or end with code, as the tests have
  them today
- [x] 1.4 Scenario "Words with other markup"
- [x] 1.5 Scenario "A sentence that looks like an option"; also in a list, as the tests have it today
- [x] 1.6 Scenario "Two short sentences", and 0.7 seconds before the next paragraph

## 2. The narrator's voice (spec design-page)

- [x] 2.1 Scenario "A voice and a pace in the settings"
- [x] 2.2 Scenario "Nothing about the narrator"
- [x] 2.3 Scenario "Loom's own settings"
- [x] 2.4 Scenario "A setting that can't be used", each of its cases

## 3. The page (spec design-page)

- [x] 3.1 Scenario "A page for a pull request"
- [x] 3.2 Scenario "A design that holds HTML"
- [x] 3.3 Scenario "A design without a summary", each of its cases
- [x] 3.4 The spec's other scenarios still pass, with designs that have only a summary

## 4. What goes

- [x] 4.1 Nothing in `internal/designpage`, `cmd/design-page` and `config/design-page.yaml` is there only for scenes or actors. The tests of scenes and actors
  are gone, except where 1.2 and 3.3 take an older design with a script

## 5. Documentation

- [x] 5.1 `docs/usage.md` says that the page plays the summary in one voice, and which settings there are, and no longer speaks of a script, scenes or actors
