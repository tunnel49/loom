## Summary

Every design can now get a page that reads it aloud. But somebody still has to ask for it. With this change, the factory
asks by itself. As soon as it opens a pull request with a new design, it sends one short message to Starling, where the
pages are made. Then it waits a few minutes, and shows you the link. And if the recording fails? Then nothing is lost.
The design is there, and the pull request is open. You just get a warning that says why you have to read this one
yourself. So who gets the key that lets the factory send that message? Nobody new. The job that opens pull requests
already has it, and it gets a version that works for Starling only. What could go wrong? The message could get lost, or
the wait could take long. After half an hour, the factory stops waiting and says so. If you say yes, you no longer have
to ask for a recording.

## Script

Setting: a Task needs a design, and the factory has been asked to write it.

Actors: Narrator; Flow, which leads the work; Finalizer, which opens the pull request; Starling, which records.

### Scene 1: The page comes by itself

**Finalizer:** The design is written, and its pull request is open. Starling, please record it. Here is the exact version.

**Starling:** I am on it. Give me a few minutes.

**Flow:** Then I wait. I know the pull request, and I know what your work will be called.

**Starling:** Done. The page is on the site.

**Narrator:** The flow puts the link on its page, right beside the pull request. And nobody had to ask.

*A proposal with a design, The design is recorded*

### Scene 2: The voice fails

**Narrator:** This time, the script of the design is missing a scene heading.

**Starling:** I can't record this. I have written down why.

**Flow:** Is that a reason to fail? No. The design was my job, and it is done.

**Narrator:** So the flow ends well, with a warning, and a link to what Starling wrote.

*The recording fails*

### Scene 3: Nobody answers

**Finalizer:** I asked Starling, but GitHub says it can't find it.

**Flow:** Then I don't wait for something that never comes. I pass on what GitHub said.

**Narrator:** And when the message does arrive, but no work ever starts?

**Flow:** I give it half an hour. After that, I say that I saw nothing, and I stop.

*The request was refused, No run shows up*

## What happens when

```mermaid
sequenceDiagram
  participant flow as Flow propose<br/>[Temporal]
  participant finalize as Job finalize<br/>[the step's run in loom]
  participant starling as tunnel49/starling<br/>[GitHub Actions]
  flow->>finalize: starts the step
  finalize->>finalize: opens the pull request
  finalize->>starling: repository_dispatch, record-a-design
  finalize-->>flow: pull request, and that it asked
  loop until the run has ended, 30 minutes at most
    flow->>starling: looks for the run "repository#issue"
  end
  starling-->>flow: succeeded or failed
  flow->>flow: links the page, or warns
```

## Decisions

1. **The job finalize asks, and the flow waits.** The message takes a right to write to `starling`. GitHub gives the App's
   token only to the job finalize of a sandbox run. If the flow's own job were to ask, the App would have to trust a second
   job, with the right to write to every repository that the App is on.
2. **The flow still follows the recording,** as it follows the step. Without that, a recording that fails would be seen by
   nobody, and Temporal wouldn't know about a part of the work.
3. **The run is found by its title and time,** because GitHub's answer to the message is empty.
