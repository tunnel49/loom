## Summary

We want the factory to build software in Rust, and not only in Go. Today every agent works in the same container image. It has
the tools for Go, and none for Rust. Why not add them there? Because they are large, and every step would download them, also
when the work is in Go. So Rust gets an image of its own, and that is the next change. This one makes it possible to choose.
How does the factory choose? By the language of the Task. The Task's design can name it, and you approve that with the rest of
the design. When it doesn't, the factory looks at the files at the top of the repository, which usually tell. So what could go
wrong? A repository can have two languages, and the design may forget to say which one the work is in. Then the step stops
before the agent starts, and says what is missing. If you say yes, nothing changes yet, since there is still only one image.

## Script

Setting: a repository with code in Go and in Rust, once there is an image for Rust.

Actors: Narrator; Prepare, the job that gets a step ready; Act, the job that starts the agent.

### Scene 1: The design says Rust

**Prepare:** The Task's design says that the work is in Rust. I pass that on.

**Act:** Then I start the agent in the image for Rust. I do the same for the reviews of this change.

*A change that names its language, A review of a change that is archived*

### Scene 2: The design doesn't say

**Prepare:** This design names no language, and the repository has both Go and Rust. I stop here. The log says that the design
needs a line with the language.

**Narrator:** No agent has started, so nothing is lost but a minute. In a repository with only Go, the design needs no such
line.

*Several languages and a change that names none, A Go repository*

## How a step gets its image

```mermaid
flowchart TD
  A{"Does the change name a language?"} -- yes --> B{"Does it have an image?"}
  B -- yes --> L["The image for that language"]
  B -- no --> F["The step fails and says what to write"]
  A -- no --> C{"How many languages do the files in the root tell?"}
  C -- one --> L
  C -- none --> P["The default image, today's"]
  C -- several --> D{"Is the step told a change?"}
  D -- yes --> F
  D -- no --> P
```

## Choices

- **The change says the language, and not the issue.** It is approved together with the design, and the build, the fixes and
  the reviews all find it in the same place.
- **It doesn't follow from the files that the work will touch.** Nobody knows them before the build, and a review would then
  run in another image than the build when a pull request also touches a page of text.
- **No image without a language.** Steps that only write text would download less, but they work in today's image, and it would
  be one more image to publish and look after.
