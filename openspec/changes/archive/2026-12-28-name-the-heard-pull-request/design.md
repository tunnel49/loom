## Summary

You can listen to a design today, on a page of its own. But which design is it? The page only says "the pull request", and with two of
them open you can't tell one from the other. The way there is long too: in the pull request, the link comes after the text, although
you wanted to listen instead of read. With this change, the page says the title and the number of its pull request, and the pull
request begins with the link. What could go wrong? The title could be missing when the page is made. Then the page shows the
repository and the number, and you still know where you are. And if somebody changes the title later, the page keeps the old one until
the design is recorded again. If you say yes, you find the recording at once, and see what it is about.

## Script

Setting: the factory has designed that changes are reviewed without a second model, and opens the pull request for it.

Actors: Narrator; Finalize, the job that opens the pull request; Starling, the workflow that makes the page; Owner, who approves the design.

### Scene 1: From the pull request to the page

**Finalize:** I open the pull request. Its first line is the link to the page, and What comes after it.

**Finalize:** I also ask Starling for the recording, and give it the title.

**Owner:** I open the link. The button to play is at the top, and right below it stands: changes are reviewed without a second model.

*A proposal with a design, A page for a pull request*

### Scene 2: There is no title

**Narrator:** Starling still works as it did before this change, and doesn't pass the title on.

**Starling:** I make the page all the same. In place of the title it has the name of the repository and the number.

**Owner:** That is less, but I can tell which pull request it is.

*A page without a title*

## Choices

- **The title comes with the request, instead of being read from GitHub when the page is made.** The job that makes the page has no rights
  and fetches only the design. The finalize job knows the title already.
- **The title can be left out.** The command and the workflow that calls it are in two repositories, so for a while only one of them
  knows about it. Without this, every recording in between would fail.
- **The link is above `## What`, not its first line.** What says what the change does. The conventions leave the place above it for
  everything else.
