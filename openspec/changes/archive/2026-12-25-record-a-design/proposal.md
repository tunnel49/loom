## Why

A change's `design.md` starts with a summary and a script that are written to be heard
([loom#647](https://github.com/tunnel49/loom/issues/647)). Nothing plays them: a person who wants to listen before
deciding on a change has to ask for a recording each time. A page made by hand on 2026-12-24, from the summary of
[loom PR 632](https://github.com/tunnel49/loom/pull/632), was liked.

Task: [loom#651](https://github.com/tunnel49/loom/issues/651), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

A new command, `cmd/design-page`, turns a `design.md` into one web page that plays it, with a voice for each actor and
the text underneath. A person runs it from a checkout of loom:

```
KOKORO_MODEL=<the model's folder> go run ./cmd/design-page <design.md> <the pull request's address> <the page to write>
```

`config/design-page.yaml` says which voice each actor gets and how fast they speak.

## Capabilities

### New Capabilities

- `design-page`: adds "The summary and the scenes are heard", "Sentences are heard apart", "An actor keeps one
  voice", "Voices and pace are settings", "The page is one file that plays the recording", "The design's text is only
  text" and "Without a whole recording there is no page".

### Modified Capabilities

None.

## What a design looks like

```markdown
## Summary
One or more paragraphs.

## Script
The setting and the actors, in any form.

### Scene 1: The reviewer finds a fault
**Narrator:** The build has ended.

**Reviewer:** No. A second run starts over.

*A build that is started twice, A review that fails*

## Decisions
Anything.
```

A section ends at the next heading of level one or two. A heading inside a fenced block is no heading.

## The settings file

This is the file to ship. The narrator's voice was chosen after a comparison. The others are a start, to be changed after
listening.

```yaml
narrator: {voice: af_heart, pace: 1.0}
# By the name in the script, such as "Reviewer: {voice: am_michael, pace: 1.1}". A higher pace is faster.
actors: {}
# For the actors not named above, in the order in which they first speak.
others:
  - {voice: am_michael, pace: 1.0}
  - {voice: bm_george, pace: 1.0}
  - {voice: af_bella, pace: 1.0}
  - {voice: am_fenrir, pace: 1.0}
  - {voice: bm_fable, pace: 1.0}
```

A voice is given by its name in the model. Its number is its place in this list, which starts at 0: `af_alloy`,
`af_aoede`, `af_bella`, `af_heart`, `af_jessica`, `af_kore`, `af_nicole`, `af_nova`, `af_river`, `af_sarah`, `af_sky`,
`am_adam`, `am_echo`, `am_eric`, `am_fenrir`, `am_liam`, `am_michael`, `am_onyx`, `am_puck`, `am_santa`, `bf_alice`,
`bf_emma`, `bf_isabella`, `bf_lily`, `bm_daniel`, `bm_fable`, `bm_george`, `bm_lewis`. So `af_heart` is 3 and `bm_lewis`
27. The model's other voices aren't English, and are refused.

## The programs it starts

Both are found on the `PATH`, and neither is in the agent's sandbox. Tests pass stand-ins for them.

- **Speech:** `sherpa-onnx-offline-tts`, [release 1.13.8](https://github.com/k2-fsa/sherpa-onnx/releases/tag/v1.13.8),
  with the model [`kokoro-multi-lang-v1_0`](https://github.com/k2-fsa/sherpa-onnx/releases/download/tts-models/kokoro-multi-lang-v1_0.tar.bz2),
  whose folder is in `KOKORO_MODEL`. It is started once for each sentence, and writes a WAV file (one channel, 16 bits,
  24,000 samples a second). A length scale is 1 divided by the pace.

  ```
  sherpa-onnx-offline-tts --kokoro-model=<folder>/model.onnx --kokoro-voices=<folder>/voices.bin
    --kokoro-tokens=<folder>/tokens.txt --kokoro-data-dir=<folder>/espeak-ng-data
    --kokoro-lexicon=<folder>/lexicon-us-en.txt --kokoro-length-scale=<length scale>
    --sid=<the voice's number> --output-filename=<file>.wav <the sentence>
  ```

  A newer release doesn't do. From 2.0.0 on the program ignores `--kokoro-data-dir`, and then 2.0.4 leaves out every
  word that its own list lacks, such as "decides", while it still ends without an error. `docs/usage.md` says so too.

- **MP3:** `ffmpeg`, started once for the whole recording, at 64 kbit/s. That makes a page of about 400 KB for 37 seconds,
  where WAV would make one of over 2 MB.

  ```
  ffmpeg -nostdin -hide_banner -loglevel error -y -i <recording>.wav -codec:a libmp3lame -b:a 64k <recording>.mp3
  ```

## Limits to hold to

- No new Go module. The YAML module that `go.mod` names reads the settings.
- The command makes no request to a network, and neither does the page.
- A sentence ends at `.`, `!`, `?` or `…`, with a closing quote or bracket after it if there is one, when a space follows
  and the next letter isn't a small one. So "2.5" and "e.g. this" stay whole.
- An iPhone plays sound only from a tap, so the page starts it from the button and never by itself.
- The page has to be readable and usable on a phone's narrow screen.

## Impact

- New: `cmd/design-page`, a package under `internal/`, `config/design-page.yaml`, and a section in `docs/usage.md`.
- It is a tool for a person at their own machine. No step, flow or workflow runs it, and it publishes nothing.
- The two calls above, the voices' numbers and the model's address were tried with the programs on 2026-12-25, with this
  change's own design, and are right. The tests use stand-ins, so before the merge a person makes a page with the command
  itself, and plays it on an iPhone with the button and the bar.
- One start for each sentence loads the model each time. The 45 sentences of this change's design, 127 seconds of sound,
  took about a minute with four at a time on four cores, and longer one by one. The page was 1.4 MB.
