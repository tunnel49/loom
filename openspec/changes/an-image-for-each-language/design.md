## Summary

Every agent in the factory works in the same room, with the same tools on the wall. Today those are the tools for one
programming language. Soon we want to build something in another, and its tools are heavy. If we hang them on the same wall,
everybody carries them, also those who never use them. So what changes? There is a plain room, with what every agent needs, and
for each language a copy of it with that language's tools. How does the factory know which room to use? Each piece of work is in
one language. Most projects are too, and then a file at the top of the project tells which, and nobody has to say anything. A
project with several languages is fine as well: then the plan for the work says which one it is in, and you approve that
together with the rest of the plan. So what could go wrong? The plan may forget to say it. Then the factory stops and tells
you what to write, rather than guess. If you say yes, nothing looks different at first, because both rooms start out as the
one we have. The new ones come when you put them in place.

## Script

Setting: the factory's corridor, early in the morning. There are two doors, and work is waiting outside.

Actors: Narrator; Porter, who shows each agent to a room; Agent, who does the work; Guard, who checks where a room was built.

### Scene 1: A project in Go

**Porter:** There is a file at the top of this project that says Go. You get the room with the Go tools.

**Agent:** I didn't get to see that file.

**Porter:** You don't have to. I looked at the whole project before I handed you your part of it.

*A Go repository*

### Scene 2: A project with nothing to build

**Porter:** Only text here, and no file that names a language. You get the plain room.

**Agent:** It has what I need, and I had less to carry.

*A repository without a language*

### Scene 3: Two at once

**Porter:** This one says two languages at the top. Which one is the work in?

**Agent:** The plan has a line for that. It says Rust.

**Porter:** Then you get the room with the Rust tools. Whoever reviews your work gets the same one.

*A change that names its language, A review of a change that is archived*

### Scene 4: The plan that forgot

**Porter:** Two languages at the top again, and this plan doesn't say which.

**Narrator:** He doesn't open any door. He writes down both languages, and the line that is missing from the plan.

*Several languages and a change that names none*

### Scene 5: A room from somewhere else

**Guard:** This room has the right sign on the door, but it wasn't built in our own workshop.

**Porter:** It's only the plain one.

**Guard:** I check every room the same way. Nobody goes in.

*An image from elsewhere*

## How a step gets its image

```mermaid
flowchart TD
  A{"Does the change name a language?"} -- yes --> B{"Does it have an image?"}
  B -- yes --> L["The image for that language"]
  B -- no --> F["The step fails and says what to write"]
  A -- no --> C{"How many languages do the files in the root tell?"}
  C -- one --> L
  C -- none --> P["The base"]
  C -- several --> D{"Is the step told a change?"}
  D -- yes --> F
  D -- no --> P
```

## Choices

- **The change says the language, and not the issue.** It is approved together with the design, and the build, the fixes and
  the reviews all find it in the same place.
- **It doesn't follow from the files that the work will touch.** Nobody knows them before the build, and a review would then
  run in another image than the build when a pull request also touches a page of text.
- **No list of allowed languages for each repository.** Every image is built by loom and checked, so a wrong name costs a
  failed run and nothing else.
- **The list of images says which file stands for which language, and the code doesn't.** A list in the code would have to know
  Rust now for the rule about several languages to mean anything. This way the rule can be tested today, and a new language starts to count when its image gets its line. The price is that a
  forgotten line gives the base without a word. A test holds the lines that there are.
- **Lines of words, and not YAML.** The file keeps its name, which has no ending, and our YAML files end in `.yaml`.
- **One file with a target for each image, and not a folder for each.** The base is then in one place, and an image for a
  language can't be built on an older one.
- **A package for each image, and not one package for all.** The name then says which image a digest is, and a test can see
  when two are swapped.
