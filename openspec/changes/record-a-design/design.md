## Summary

Every change starts with a design that is written to be heard. But whoever wants to listen has to ask for a recording,
every time. With this change, a command makes it. It reads the summary and the scenes, gives each actor a voice, and puts
everything into a single web page. You press a large button and listen, with the text underneath. Does the text leave your
machine? No. A free program makes the voices right there. So what could go wrong? A voice may sound odd, or speak too
fast. That is why voices and pace are settings, which you can change after listening. And the agent that builds this can't
hear anything. It works with a stand-in. So before the merge, a person has to make a real page and play it on a phone. If
you say yes, you get the command, and you still start it yourself.

## Script

Setting: a pull request with a proposed change is open, and a person has to decide on it.

Actors: Narrator; Person, who decides on the change; Command, which makes the page.

### Scene 1: A design is played

**Narrator:** A person has a design to decide on, and would rather listen than read.

**Person:** Here is the design, and the address of its pull request. Make me a page.

**Command:** I read the summary first, in the narrator's voice. Then the scenes. You have a voice in them, and so do I, and we keep them to the end.

**Person:** And the diagram? The decisions at the bottom?

**Command:** I leave those out. They are for reading. The page has a link to the pull request, where you find them.

*A whole design, Parts that aren't heard, Actors in two scenes, A page for a pull request*

### Scene 2: A voice doesn't fit

**Person:** The reviewer sounds far too slow. Do I need a programmer for that?

**Command:** No. Write the reviewer's name in the settings file, with another voice and a higher pace. Then start me again.

**Narrator:** The person does, but misspells the voice.

**Command:** I don't know that voice, so I made no page. This is the setting that is wrong.

*An actor in the settings, A setting that can't be used*

### Scene 3: The voice breaks off

**Narrator:** Next time, a file of the speech program is missing.

**Command:** The speech program stopped in the middle. This is what it said, word for word. I made no page.

**Person:** Not even half of one?

**Command:** No. You might take half a design for the whole. The page from last time is still there, as it was.

*The speech program fails*

## What talks to what

```mermaid
flowchart LR
  person(["Person"])
  subgraph machine["The person's machine"]
    command["design-page<br/>[command, Go]"]
    speech["sherpa-onnx with Kokoro<br/>[program and model]"]
    mp3["ffmpeg<br/>[program]"]
    page["The page<br/>[one HTML file]"]
  end
  pr["Pull request<br/>[GitHub]"]
  person -- "design, pull request's address" --> command
  command -- "one sentence, a voice, a pace" --> speech
  command -- "the whole recording" --> mp3
  command -- writes --> page
  person -- listens --> page
  page -. links .-> pr
```

## Decisions

1. **MP3, made by `ffmpeg`.** The speech program writes only WAV. A page with WAV inside needs no second program, but is
   about six times as large: some 4 MB for each minute, against some 600 KB. The page that was tried and liked held MP3.
2. **One start of the speech program for each sentence.** In the trial, "No. A second run" came out as one breath when a
   line was spoken at once. The price is that the model is loaded more often.
3. **Actors without a setting get the next voice of a list.** Every design has its own actors, so naming each of them in
   the settings first would mean an edit for almost every page.
4. **The setting and the actors aren't heard,** since the Task asks for the summary and the scenes. The scenes' headings
   are, so that a listener knows when a new one starts.

## Risks

- A newer release of the speech program leaves out words without an error. → The release is fixed, and `docs/usage.md`
  says why.
- The tests use stand-ins for both programs. → A person makes a real page before the merge.
- The design is written by an agent and played before anyone has read it. → Its text is shown as text only, and never
  reaches a program as an option.
