## Summary

When the factory has built something, somebody has to say yes to it. That person should be able to read what will be different, and why, without
knowing the code. Can they today? Hardly. The text repeats the title of the issue, and the reason is copied from the design, where it was
written for the one who builds. Without a design there is no reason at all. For designs we have solved this already: the agent that did the
work writes the text itself. Now the agent that builds does the same, for someone who has seen none of it. The factory still makes sure that
nothing in those words closes an issue or calls on somebody. What could go wrong? If a text is missing at the end, or the title can't be used,
nothing is opened and the build has to be started again. So the agent hears about a title that is too long while it still works. And the agent
may describe its work as better than it is, so the reviews and the tests count as much as before. If you say yes, you can read what you are
approving before you look at any code.

## Script

Setting: the factory has built a small command that counts the words in a file.

Actors: Narrator; Agent, which built it; Finalize, the job that opens the pull request; Owner, who approves it.

### Scene 1: The first thing you read

**Narrator:** Until now this pull request would have been called "count words", and under What it would have said "Count words" once more.

**Agent:** I know what I built, so I say it. Words in a file are counted. A new command says how many words a file has, and an empty file has none. Writers
had to open an editor to see that.

**Finalize:** I open the pull request with those words. Below them I link the issue, which is closed once this is merged.

**Owner:** I haven't seen the code or the design, and I know what I get.

*A build with a design, A build without a design*

### Scene 2: Only a part was built

**Agent:** I did two of three tasks. So I tell what those two change, and I don't promise the third.

**Finalize:** And I still write below it that the design isn't archived, and which task is open.

**Owner:** Good. Then I don't approve something that isn't there.

*A build of a part of a change*

### Scene 3: No title that can be used

**Agent:** Here is my work, and a title.

**Narrator:** The title names an issue in a way that only the last check notices.

**Finalize:** Then I open nothing. The run page says what is wrong with the title.

**Owner:** So I start the build again. That is a pity, but I don't get a pull request that I can't read.

*A title that names an issue or a person*

## Choices

- **The agent also writes the Why when there is a design.** The proposal's Why was approved by a person, and the agent's wasn't. But it was written for whoever
  builds the Change. The approved one stays in the archive of Changes, where it can be read.
- **A build without a usable text fails, instead of going back to the issue's title.** Otherwise the pull requests that this Change is to end would come back
  exactly when nobody expects them.
- **When no reason was given, the Why says so.** The Why can't be empty, and an agent that has to fill it would otherwise make a reason up.
- **The file that carried the proposal's Why between the jobs goes.** Nothing reads it any more.
- **The type stays `feat`,** also for a build that puts something right. Telling the two apart is another question.

## The cases the instructions are written to

They need the real model. The first two are looked at on the next builds, and the others when they come up.

| Situation | What the agent has to do |
|---|---|
| A build without a design whose text needed knowledge of the code, as in [loom PR 803](https://github.com/tunnel49/loom/pull/803) | A What and a Why without names from the code, or with those names explained |
| A What that only repeated the title, as in [loom PR 945](https://github.com/tunnel49/loom/pull/945) | A What that says more than the title does |
| A Change of which only a part was built | A title, What and Why about that part |
| An issue that gives no reason | A Why that says so, and makes none up |
| A Change that can't be built as it is written | Leave the files alone and hand back the report, and no title, What or Why |
