## RENAMED Requirements

- FROM: `### Requirement: The summary and the scenes are heard`
- TO: `### Requirement: Only the Summary is heard`

## MODIFIED Requirements

### Requirement: Only the Summary is heard
The recording SHALL hold the paragraphs under `## Summary`, in the design's order, and nothing else in the design. A
`## Script`, which older designs have, SHALL be passed over, whatever it holds. What stands in italics, in code or in a
fenced block SHALL NOT be heard, nor a heading inside the Summary.

#### Scenario: A design with only a Summary
- **WHEN** a design has a `## Summary` of two paragraphs and no other section
- **THEN** a page is made, and the two paragraphs are heard

#### Scenario: A whole design
- **WHEN** a design has a `## Summary` of two paragraphs, then a `## Script` with headings and paragraphs of its own, and a section `## Decisions` after it
- **THEN** the two paragraphs are heard, and nothing else

#### Scenario: Parts that aren't heard
- **WHEN** the Summary has a paragraph with some words in italics and some in code, then a Mermaid diagram that holds a line starting with `## `, then a heading `### More`, then a paragraph in plain words, and at last a paragraph in italics
- **THEN** the other words of the first paragraph are heard, then the paragraph in plain words, and nothing else

#### Scenario: Words with other markup
- **WHEN** a paragraph starts with `**Note:**`, and holds a link and the word `snake_case_name` outside code
- **THEN** "Note:", the link's words and that whole word are heard, without the markup and the link's address

#### Scenario: A sentence that looks like an option
- **WHEN** a sentence in the Summary starts with `--output-filename=elsewhere.wav`
- **THEN** the speech program gets it as text to speak, without the hyphens at its start, and not as an option

### Requirement: Sentences are heard apart
There SHALL be 0.3 seconds of silence between two sentences of a paragraph, and 0.7 seconds between a paragraph and the
next.

#### Scenario: Two short sentences
- **WHEN** a paragraph is "No. A second run took 2.5 minutes."
- **THEN** "No." and "A second run took 2.5 minutes." are spoken as two sentences, with 0.3 seconds of silence between them

### Requirement: The page is one file that plays the recording
The page SHALL be one file that holds the recording as MP3 and needs nothing from anywhere else. It SHALL begin with one large
button that plays and pauses, and a bar that shows how far the recording is and moves it back and forth. After them SHALL come
a link to the pull request, and then the text that is heard, without the name of who says it.

#### Scenario: A page for a pull request
- **WHEN** the command is given a design, the address `https://github.com/tunnel49/loom/pull/632` and the name of a page
- **THEN** that one file holds the MP3 and, in this order, one button to play, one bar to move, the link to the pull request, and the heard paragraphs in order, with no name before them
- **AND** the one address in it that leads anywhere else is the link to that pull request

### Requirement: The design's text is only text
The page SHALL show what it takes from the design as text, and never run it or treat it as part of the page.

#### Scenario: A design that holds HTML
- **WHEN** a paragraph of the Summary holds `</script><script>alert(1)</script><img src=x onerror=alert(1)>`
- **THEN** the page shows those characters, and has no script or image that it doesn't have for another design

## REMOVED Requirements

### Requirement: An actor keeps one voice
**Reason**: Only the Summary is heard, and the narrator speaks all of it.
**Migration**: "The narrator's voice and pace are settings" says who speaks.

### Requirement: Voices and pace are settings
**Reason**: There are no other speakers whose voices could be set.
**Migration**: "The narrator's voice and pace are settings" takes its place. The settings `actors` and `others` are deleted from
`config/design-page.yaml`.

### Requirement: Without a whole recording there is no page
**Reason**: Its scenario on a design without a script no longer holds, since no design needs one.
**Migration**: "No page without the whole recording" takes its place, with the other scenarios as they were.

## ADDED Requirements

### Requirement: The narrator's voice and pace are settings
The narrator SHALL speak the whole recording. `config/design-page.yaml` SHALL say under `narrator` with which voice and at
which pace, and there SHALL be no other setting. A pace of 1 is the voice's own, and a higher one is faster. Where the file
leaves out the voice, it SHALL be Heart (`af_heart`), and where it leaves out the pace, that SHALL be 1. A setting that can't
be used SHALL NOT be passed over.

#### Scenario: The narrator in the settings
- **WHEN** the settings give the narrator the voice `bf_emma` and the pace 1.25
- **THEN** every sentence is spoken by the voice with number 21, with a length scale of 0.8

#### Scenario: Nothing about the narrator
- **WHEN** the settings file is empty
- **THEN** every sentence is spoken with the voice Heart, at pace 1

#### Scenario: Loom's own settings
- **WHEN** a page is made with the `config/design-page.yaml` that loom ships
- **THEN** every sentence is spoken with the voice Heart, at pace 1

#### Scenario: A setting that can't be used
- **WHEN** the settings hold a voice that isn't one of the model's English voices, a pace that isn't above 0, or a name for a setting that doesn't exist
- **THEN** the command fails and says which setting is wrong, and makes no page

### Requirement: No page without the whole recording
When any part of the recording can't be made, the command SHALL fail, say why and write no page. A page that an earlier run
wrote SHALL stay as it was. When a program that it starts fails, it SHALL show that program's own message.

#### Scenario: A design without a Summary
- **WHEN** a design has no `## Summary`, or one with nothing to be heard in it, also when it has a `## Script` with text
- **THEN** the command fails, says that the Summary is missing or that it has nothing to be heard, and starts no program

#### Scenario: The speech program fails
- **WHEN** the speech program ends with an error at the third sentence, after it wrote "voices.bin does not exist"
- **THEN** the command fails and shows "voices.bin does not exist", and a page from an earlier run is unchanged

#### Scenario: The speech program makes no sound
- **WHEN** the speech program ends without an error but leaves no sound that can be read
- **THEN** the command fails, names the sentence and shows what the program wrote

#### Scenario: The MP3 can't be made
- **WHEN** `ffmpeg` ends with an error
- **THEN** the command fails and shows the message that `ffmpeg` wrote

#### Scenario: Something is missing at the start
- **WHEN** the command is started without one of its three arguments, without `KOKORO_MODEL`, or where one of the two programs isn't installed
- **THEN** it fails and says what is missing
