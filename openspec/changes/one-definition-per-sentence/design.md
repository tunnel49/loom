## Summary

Our specs run as tests, and each sentence in them has some code that says what to check. Where is that code? Today it lives
next to one part of the factory, and only that part can use it. If another part wants the same sentence, it has to write the
code again. Then one sentence means two things, and nobody notices, because every test still passes. So what changes? All of
that code moves to one place, and every spec runs from there. If someone defines a sentence a second time, everything stops
and the sentence is named. What could go wrong? It is mostly a move, and a move can drop something on the way. That is why the
scenarios themselves don't change: they pass before, and they have to pass after. If you say yes, a sentence means the same
wherever you read it. And later, somebody who can't see the factory's code can be the one who says what it means.

## Script

Setting: a factory with several workshops, and one language that all of them describe their work in.

Actors: Narrator; Smith and Weaver, who work in two of the workshops; Runner, which tries what the specs say.

### Scene 1: One meaning for all

**Smith:** My spec says that the agent changed no file.

**Weaver:** So does mine.

**Runner:** Then I check the same thing for both of you. There is one definition, and it is in a place of its own.

### Scene 2: Two meanings

**Weaver:** In my workshop, waving means something else. I write my own definition.

**Runner:** Now I have two for the same sentence. I run nothing, and I say which sentence it is.

**Smith:** So we agree on what waving is, or one of us finds another word.

*A sentence that is defined twice*
