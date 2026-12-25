## Summary

Every sentence in our specs has some code that checks whether it is true. But who checks that code? Suppose it always says
yes. Then every spec with that sentence passes, whatever happens, and it looks as if all is well. We have had that once
already. So what changes? Beside each sentence we keep a small story in which it isn't true, and we run that too. If the code
says yes to that story as well, the tests fail, and we know that the sentence checks nothing. What could go wrong? One story
shows one way to be wrong, and the code could still miss another. For that we also plant faults in the factory's own code, and
that comes on its own. If you say yes, a sentence is no longer something we only hope to rely on. It has been seen to say no.

## Script

Setting: a glossary of sentences, and the code that checks them.

Actors: Narrator; Asker, who runs the scenarios; Checker, the code behind one sentence.

### Scene 1: It can say no

**Narrator:** In this story nobody says hello.

**Asker:** Has somebody said hello?

**Checker:** No.

**Asker:** Good. I wanted to hear you say it once.

*A sentence that can fail*

### Scene 2: It always says yes

**Narrator:** The same story, and another Checker.

**Asker:** Has somebody said hello?

**Checker:** Yes, of course.

**Asker:** But nobody did! Then I can't believe you the other times either. I stop here, and I say which sentence it was.

*A definition that always agrees*

### Scene 3: No for the wrong reason

**Narrator:** Now the story breaks off before the question is asked.

**Asker:** That is a no as well, but it says nothing about the Checker. This one doesn't count.

*A counterexample that fails too early*

### Scene 4: A new sentence

**Narrator:** Somebody adds a sentence and forgets the story in which it isn't true.

**Asker:** I ask for one, before the sentence is used at all.

*A sentence with no counterexample*
