# design-page Specification

## Purpose

Says how a change's `design.md` becomes a web page that plays its summary and its script.

## Requirements

### Requirement: Only the summary is heard
The recording SHALL hold the paragraphs under `## Summary`, in the design's order and in the narrator's voice, and nothing
else of the design. What stands in italics, in code or in a fenced block SHALL NOT be heard.

#### Scenario: A design with only a summary
- **WHEN** a design has a summary of two paragraphs and nothing else
- **THEN** the page is made, and the two paragraphs are heard, both in the narrator's voice

#### Scenario: A whole design
- **WHEN** an older design has a summary of two paragraphs, a section `## Script` with headings and paragraphs, and a section `## Decisions` after it
- **THEN** the two paragraphs are heard, and nothing else

#### Scenario: Parts that aren't heard
- **WHEN** a summary has a paragraph with some words in italics and some in code, then a Mermaid diagram that holds a line starting with `## `, then a paragraph in plain words, and at last a paragraph in italics
- **THEN** the other words of the first paragraph are heard, then the paragraph in plain words, and nothing else

#### Scenario: Words with other markup
- **WHEN** a paragraph holds words in bold, a link and the word `snake_case_name` outside code
- **THEN** the words in bold, the link's words and that whole word are heard, without the markup and the link's address

#### Scenario: A sentence that looks like an option
- **WHEN** a sentence in the summary starts with `--output-filename=elsewhere.wav`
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
a link to the pull request, and then the text that is heard, without the name of a speaker.

#### Scenario: A page for a pull request
- **WHEN** the command is given a design, the address `https://github.com/tunnel49/loom/pull/632` and the name of a page
- **THEN** that one file holds the MP3 and, in this order, one button to play, one bar to move, the link to the pull request, and the heard text in order, with no "Narrator" beside it
- **AND** the one address in it that leads anywhere else is the link to that pull request

### Requirement: The design's text is only text
The page SHALL show what the design holds as text, and never run it or treat it as part of the page.

#### Scenario: A design that holds HTML
- **WHEN** a paragraph of the summary holds `</script><script>alert(1)</script><img src=x onerror=alert(1)>`
- **THEN** the page shows those characters, and has no script or image that it doesn't have for another design

### Requirement: The page names its pull request
The words of the page's link to the pull request, and the page's own title, SHALL be the pull request's title and its number.
When the command isn't given the title, they SHALL be the name of the repository and the number. The title SHALL be shown as
text. An address that isn't the one of a pull request on GitHub SHALL be refused before any program is started.

#### Scenario: A page that names its pull request
- **WHEN** the command is given the address `https://github.com/tunnel49/loom/pull/632` and the title `docs: designs can be heard`
- **THEN** the link to the pull request and the page's title are both `docs: designs can be heard (#632)`

#### Scenario: A page without a title
- **WHEN** the command is given that address and no title, or an empty one
- **THEN** the page is made, and the link to the pull request and the page's title are both `loom#632`

#### Scenario: A title that holds HTML
- **WHEN** the title is `</title><script>alert(1)</script>`
- **THEN** the page shows those characters in the link and in its title, and has no script that it doesn't have for another title

#### Scenario: An address that isn't a pull request's
- **WHEN** the address is `https://github.com/tunnel49/loom/issues/632`, or that of a pull request on another host
- **THEN** the command fails, says that the address isn't a pull request's, and makes no page

### Requirement: The narrator's voice and pace are settings
`config/design-page.yaml` SHALL say which voice and which pace the narrator gets. A pace of 1 is the voice's own, and a higher
one is faster. Where the file leaves out the voice, it SHALL be Heart (`af_heart`), and where it leaves out the pace, that
SHALL be 1. A setting that can't be used SHALL NOT be passed over.

#### Scenario: A voice and a pace in the settings
- **WHEN** the settings give the narrator the voice `bf_emma` and the pace 1.25
- **THEN** every sentence is spoken by the voice with number 21, with a length scale of 0.8

#### Scenario: Nothing about the narrator
- **WHEN** the settings are empty
- **THEN** the narrator speaks with the voice Heart, at pace 1

#### Scenario: Loom's own settings
- **WHEN** a page is made with the `config/design-page.yaml` that loom ships
- **THEN** the narrator speaks with the voice Heart, at pace 1

#### Scenario: A setting that can't be used
- **WHEN** the settings hold a voice that isn't one of the model's English voices, a pace that isn't above 0, or a name for a setting that doesn't exist
- **THEN** the command fails and says which setting is wrong, and makes no page

### Requirement: A page is made only from a whole recording
When any part of the recording can't be made, the command SHALL fail, say why and write no page. A page that an earlier run
wrote SHALL stay as it was. When a program that it starts fails, it SHALL show that program's own message.

#### Scenario: A design without a summary
- **WHEN** a design has no `## Summary`, or nothing to be heard in its summary, also when it has a `## Script`
- **THEN** the command fails, says which of the two it is, and starts no program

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
