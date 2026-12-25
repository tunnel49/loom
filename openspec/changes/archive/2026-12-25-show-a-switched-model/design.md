## Summary

Sometimes a model refuses to go on with its work, because something in it looks dangerous. Then an older model quietly takes
over and finishes. For the parts of the factory that write code, we let that happen. A build that stops halfway would cost
more. But today, nobody can see it. The code looks like any other. So how would we ever know that we chose wrong? We
wouldn't. With this change, the build says it, in one plain sentence on its pull request. Then we can find those builds,
count them, and see what became of them. What could go wrong? The sentence could be missed, because it stops nothing. And
it has never happened in a real run yet, so we have only seen it in a rehearsal. If you say yes, you get the sentence, and
nothing else changes.

## Script

Setting: a builder is writing code in the factory.

Actors: Narrator; Builder, the model that began; Stand-in, an older model; Person, who approves the change.

### Scene 1: Someone else finishes

**Builder:** This is about passwords and locked rooms. I'm not going on with it.

**Stand-in:** Then I will. Here is the code, and the tests pass.

**Narrator:** Until now the story ended there. Now the pull request starts with a sentence: after a refusal, the stand-in went on with the builder's work.

**Person:** Good to know. I'll look a little closer at this one.

*Another model went on*

### Scene 2: The stand-in stops too

**Builder:** I'm not going on with it.

**Stand-in:** Neither am I.

**Narrator:** The build fails, as it would today. But its page now says that two models refused, so nobody has to guess why.

*The other model fails too*

### Scene 3: An ordinary day

**Builder:** Done, and nobody had to help me.

**Narrator:** The page names the one model that did the work. There is no warning, and the pull request looks as it always did.

*One model*
