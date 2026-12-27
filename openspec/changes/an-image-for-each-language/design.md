## Summary

Every agent in the factory works in the same room, with the same tools on the wall. Today those are the tools for one
programming language. Soon we want to build something in another, and its tools are heavy. If we hang them on the same wall,
everybody carries them, also those who never use them. So what changes? There is a plain room, with what every agent needs, and
for each language a copy of it with that language's tools. How does the factory know which room to use? It looks at the project
itself, where a file at the top says what language it is written in. If there is no such file, the agent gets the plain room.
So what could go wrong? A project may have two languages at the top. Then the factory stops and says so, rather than guess.
And a project that hides its language further down gets the plain room, without its tools. If you say yes, nothing looks
different at first, because both rooms start out as the one we have. The new ones come when you put them in place.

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

**Narrator:** Nobody has told him. So he doesn't open any door, and writes down the two files that he found.

*Files of two languages*

### Scene 4: A room from somewhere else

**Guard:** This room has the right sign on the door, but it wasn't built in our own workshop.

**Porter:** It's only the plain one.

**Guard:** I check every room the same way. Nobody goes in.

*An image from elsewhere*

## Choices

- **The list of images says which file stands for which language, and the code doesn't.** A list in the code would have to know
  Rust now for the rule about two languages to mean anything, and a Rust repository would then fail until its image is there.
  This way the rule can be tested today, and a new language starts to count when its image gets its line. The price is that a
  forgotten line gives the base without a word. A test holds the lines that there are.
- **Lines of two words, and not YAML.** The file keeps its name, which has no ending, and our YAML files end in `.yaml`.
- **One file with a target for each image, and not a folder for each.** The base is then in one place, and an image for a
  language can't be built on an older one.
- **A package for each image, and not one package for all.** The name then says which image a digest is, and a test can see
  when two are swapped.
