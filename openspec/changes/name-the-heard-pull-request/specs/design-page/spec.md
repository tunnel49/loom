## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: The page is one file that plays the recording
The page SHALL be one file that holds the recording as MP3 and needs nothing from anywhere else. It SHALL begin with one large
button that plays and pauses, and a bar that shows how far the recording is and moves it back and forth. After them SHALL come
a link to the pull request, and then the text that is heard, with the name of who says it.

#### Scenario: A page for a pull request
- **WHEN** the command is given a design, the address `https://github.com/tunnel49/loom/pull/632` and the name of a page
- **THEN** that one file holds the MP3 and, in this order, one button to play, one bar to move, the link to the pull request, and the heard text in order, each scene's paragraphs with their actor's name
- **AND** the one address in it that leads anywhere else is the link to that pull request
