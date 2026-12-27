## Summary

Our specs are written in a small language, and its glossary says what each sentence means. When a change needs a sentence that
isn't there, you should see that sentence and approve it before anything is built. The factory can write the change today,
but it can't write in the glossary. So somebody has to add the sentence by hand. What changes? The factory can now add it
itself, in the same pull request as the change that needs it. You read the change, you read the new sentence and what it
means, and you say yes or no to both. What could go wrong? The factory could change the meaning of a sentence that other
specs already rest on. That it can't do: it may add, and everything that was there stays. It could also add sentences that
nobody needs, and that is for you to refuse. If you say yes, the language can grow without anyone writing by hand, and still
only when you agree.

## Script

Setting: a factory that writes a change before it builds it, and a glossary of the sentences it may use.

Actors: Narrator; Proposer, who writes changes; Checker, a program that looks at what the Proposer hands in; Owner, who
approves.

### Scene 1: A new sentence

**Proposer:** I have to say that somebody waves. The glossary has no such sentence, so I add it, and say what it means.

**Checker:** One change, one new line, and all the old lines are still there. It may pass.

**Owner:** I see the new sentence beside the change that needs it. I approve both.

*A change with a new sentence*, *What the propose agent can change*

### Scene 2: An old sentence is bent

**Proposer:** Greeting almost says what I need. I change what it means a little.

**Checker:** No. Other specs use that sentence. You can add one, but not change one.

*An old sentence is changed*

### Scene 3: A sentence with nothing behind it

**Proposer:** Here is a sentence that may be useful some day.

**Checker:** There is no change that needs it. I can't let that through.

*A new sentence and no change*
