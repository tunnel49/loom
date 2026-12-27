## Summary

By now, every new design is read aloud on a page of its own. But where do you find that page? Today, only in the
factory's own run, where nobody looks. With this change, the link is where you already are. The pull request has it from
the start, near the top. And once the page is there, the issue behind it gets the link as well, in a short comment. Why a
comment, and not the text of the issue? Because the factory only trusts an issue that a person wrote last. If it changed
the text itself, it would refuse to build its own work. So what could go wrong? You may open the pull request too early,
before the page is ready. That is why the link says that it takes a few minutes. If you say yes, listening to a design is
one tap away.

## Script

Setting: the factory has written a design, and a person looks at it on a phone.

Actors: Narrator; Person, who decides on the design; Flow, which leads the work.

### Scene 1: The link is already there

**Person:** A new pull request. Do I have to read all of this?

**Narrator:** Right at the top there is a link: listen to the design.

**Person:** I press it, and there is nothing yet.

**Flow:** Give it a few minutes. The link says so too. The page is being made right now.

**Narrator:** A little later the person tries again, and listens on the way to the bus.

*A proposal with a design*

### Scene 2: The issue knows it too

**Flow:** The page is ready. I leave a short comment on the issue, with the same link.

**Person:** I asked for a new version of the design. Will I get another comment?

**Flow:** No. The page is new, but its address is the same. One comment is enough.

*The first recording, The design is recorded again*

### Scene 3: No comment is possible

**Narrator:** This time, GitHub doesn't let the flow write on the issue.

**Flow:** Then I say so on my own page, in GitHub's words. The design is done, and so is the recording.

**Person:** And I still have the link on the pull request.

*GitHub refuses the comment*

## Decisions

1. **A comment on the issue, and not a change to its text.** The sandbox checks who wrote the issue's text last, and only
   someone with Write in loom counts. The flow's edit would leave the Task unbuildable until a person saves the text
   again.
2. **The pull request gets its link when it is opened,** before the page exists. The address is known by then, and
   changing the description later would take another step that can fail.
3. **The issue gets its link only when the page exists,** since the flow waits for the recording anyway.

## Risks

- A recording that fails leaves a link on the pull request that leads nowhere, or to the design's earlier recording. → The
  flow's run page has the warning.
