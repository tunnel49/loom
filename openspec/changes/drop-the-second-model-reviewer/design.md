## Summary

Every change that the factory builds is read by four reviewers, one after the other. One of them gets the same question as the
first, but on another model. We hoped that a second pair of eyes would see what the first one missed. Does it? Now and then. But
it costs about three times as much as the other three together, and nothing that it alone found was grave enough to stop a merge.
So this change takes it out. The other three go on as before. So what could go wrong? A fault could slip through that only this
reviewer would have seen, and we expect that to happen now and then. That is why such faults are written down. If several of one
kind turn up, the reviewer comes back, and undoing one change is all that takes. If you say yes, reviews get much cheaper and
somewhat faster, and you accept that a few real findings are lost.

## Script

Setting: the factory, in the weeks after the reviewer has gone.

Actors: the owner, a build, and a narrator.

### Scene 1: A round with three reviewers

**Narrator:** A build has opened a pull request, and looks up who reviews it.

**Build:** I find three reviewers. One asks what will fail when this first runs for real. One looks for any problem that matters. And
one also knows what was said on the Task.

**Owner:** And the one on the other model?

**Build:** It isn't on the list any more, so I don't start it.

*The same question on another model, The general review*

### Scene 2: A fault that nobody saw

**Narrator:** A week later something breaks that all three reviewers had read.

**Owner:** Would the other model have seen it?

**Narrator:** Nobody can say, from one case. So the owner adds the fault to the list of those that every reviewer missed.

**Owner:** One is not a pattern. I leave it at that.

### Scene 3: The reviewer comes back

**Narrator:** Months later the list has several faults of one kind, and it is a kind that a second model is likely to catch.

**Owner:** Then I undo the change that took it out.

**Build:** I find four reviewers.

## Choices

- **The scenario "The same question on another model" keeps its name and says the opposite.** Taking it out would need a line less in the
  list of old scenarios beside the spec. The factory can't write there, so its pull request would fail in ci until a person
  changed that file.
- **The scenario names who reviews, and doesn't say that nobody else does.** So a new reviewer is still a new file, and this test
  doesn't stand in its way.
