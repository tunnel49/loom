## Summary

Today a design can be read aloud, but only when somebody makes the page by hand and passes it on. With this change, a
workflow does it. It takes the design of a proposed change, makes the page, and puts it on a small site of its own. You
open a link and press play. Nothing to download, and no signing in. And where do all those recordings go? Not into Loom.
They live in a separate repository called Starling, and they never become commits there either. So what could go wrong?
The design is written by an agent, and it is read aloud before any person has seen it. That is why the part that reads
it has no rights at all, and another part does the publishing. A recording can also fail. Then the old page simply stays.
One thing is still missing after this: somebody has to ask for the recording. That comes next. If you say yes, every
design can get its own page, at an address you know before the page exists.

## Script

Setting: a pull request with a proposed change is open, and its design is to be heard.

Actors: Narrator; Flow, which wrote the change; Recorder, which makes the page; Publisher, which puts it on the site.

### Scene 1: A design gets its page

**Flow:** I have opened a pull request for Loom's issue number six hundred. Please record its design.

**Recorder:** I fetch that one file, at the commit you name. Then I read it aloud, and make a page. That takes a few minutes.

**Publisher:** Give me the page. I keep it with all the others, and publish the whole site again.

**Narrator:** Why the whole site? Because that is how the site works. Whatever is left out would be gone.

**Publisher:** So I never leave one out.

*A proposed change is recorded, A second design*

### Scene 2: The design is rewritten, and broken

**Narrator:** A day later, the design has been written again. But the script was lost on the way.

**Recorder:** There is no script here. I stop, and I say so.

**Publisher:** Then I have nothing to do. Yesterday's page stays where it is.

**Flow:** Here is the design once more, with its script.

**Narrator:** Now the page at the same address plays the new one. The link never changed.

*A design that can't be recorded, A design that is written again*

### Scene 3: A design with bad intentions

**Narrator:** An agent has been tricked, and its design holds a hidden command.

**Recorder:** To me, that is text. I would say it out loud, and nothing else.

**Narrator:** And if the recorder itself were tricked?

**Recorder:** Then there is little to win. I have no key, and I may not write anywhere. All I can hand on is a page.

*The two jobs*

## What talks to what

```mermaid
flowchart LR
  flow["A flow of the factory<br/>[Temporal, loom]"]
  subgraph starling["tunnel49/starling"]
    record["Job: record<br/>[no rights]"]
    publish["Job: publish<br/>[writes the release and the site]"]
    release[("The pages<br/>[files of one release]")]
    site["The site<br/>[GitHub Pages]"]
  end
  loom["loom: design-page<br/>[command, main]"]
  design["design.md<br/>[a commit of a public repository]"]
  person(["Person"])
  flow -- "repository_dispatch" --> record
  record -- "fetches" --> design
  record -- "runs" --> loom
  record -- "the page, as the run's artifact" --> publish
  publish -- "adds or replaces the page" --> release
  release -- "all pages" --> publish
  publish -- "deploys" --> site
  person -- "opens a link" --> site
```

## Decisions

1. **The pages are the files of one release.** A publishing replaces the whole site, so all pages have to be kept
   somewhere. As commits they would fill a repository with sound that can't be taken out again. A run's artifacts are
   gone after 90 days.
2. **One workflow makes and publishes, also for the site's own files.** With two, one of them could publish the site
   without the other's pages.
3. **Recordings of one issue wait for each other, and so do publishings,** and each keeps its place in line. So the last
   design wins, and no page is dropped when several are ready at once.
4. **The commit is part of the message.** The pull request's branch can move between asking and recording.

## Risks

- A person's own token can also send the message. → Only who may write to `starling` can, and that is the same right that
  could change the site by itself.
- A page made by a design that was tricked could hold a harmful script. → `design-page` writes the design as text only,
  and the site holds nothing that a visitor signs in to.
- GitHub may refuse to replace a file of a release, if the organization makes releases immutable. → The run fails with
  GitHub's message, and the first recording shows it.
