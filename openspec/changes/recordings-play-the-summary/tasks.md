# Tasks

The test list, from the scenarios of the spec `design-page`, in the order they will be taken.

## 1. What is heard

- [ ] 1.1 Scenario "A design with only a Summary": the page is made, and holds the recording and the text
- [ ] 1.2 Scenario "A whole design"; also a script with a heading `### Scene 2 - C`, which made the command fail until now
- [ ] 1.3 Scenario "Parts that aren't heard", with the parts in the Summary; also the cases that the tests have now for italics written with
  `_`, italics that start or end with code, and a sentence of which only punctuation is left
- [ ] 1.4 Scenario "Words with other markup"
- [ ] 1.5 Scenario "A sentence that looks like an option"; also in a list
- [ ] 1.6 Scenario "Two short sentences", and 0.7 seconds before the next paragraph

## 2. The voice

- [ ] 2.1 Scenario "The narrator in the settings"
- [ ] 2.2 Scenario "Nothing about the narrator"
- [ ] 2.3 Scenario "Loom's own settings"
- [ ] 2.4 Scenario "A setting that can't be used", each of its cases; also `actors` and `others`, which are settings no more

## 3. The page

- [ ] 3.1 Scenario "A page for a pull request", without a name before a paragraph
- [ ] 3.2 Scenario "A design that holds HTML"

## 4. No page

- [ ] 4.1 Scenario "A design without a Summary", each of its cases; also a `## Summary` that stands only in a fenced block
- [ ] 4.2 The spec's other scenarios still pass, with designs that have only a Summary

## 5. What only the scenes needed is gone

- [ ] 5.1 No code, comment, test or setting for scenes, actors or their voices is left in `internal/designpage`, `cmd/design-page` and
  `config/design-page.yaml`, but for the older designs and the refused settings that the tests above need
- [ ] 5.2 `docs/usage.md` says that the page plays the Summary in the narrator's voice, and that `config/design-page.yaml` sets that voice
  and its pace. It speaks of no script, scene or actor
