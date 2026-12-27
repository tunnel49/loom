## Summary

The factory's specs are becoming tests. Each line of a scenario is a sentence, and behind each sentence there is code. We
keep a glossary of those sentences, so that a person can say what each of them means. But today the glossary is only a good
intention. Anyone who writes a test can make up a new sentence, and it works at once. What changes? A sentence that isn't in
the glossary no longer runs. And why does that matter? Because the glossary is the one place where a person sees a new
sentence and says yes to it, before anything is built on it. So what could go wrong? A sentence can be in the glossary and
still have code behind it that checks too little. This change doesn't help with that, and others will. If you say yes, the
language of our specs grows only when you have seen it grow.

## Script

Setting: a repository whose specs run as tests, and the glossary they share.

Actors: Narrator; Writer, who writes scenarios; Runner, which runs them; Owner, who approves sentences.

### Scene 1: Known words

**Writer:** Alice greets Bob.

**Runner:** I know that sentence. Somebody greets somebody. I run it, and it holds.

*A scenario in the glossary's sentences*

### Scene 2: A word nobody approved

**Writer:** I greet, and then I wave.

**Runner:** I know what greeting is. Waving isn't in the glossary, so I run none of it.

**Writer:** But I have written the code for waving!

**Runner:** Then I stop everything. Nobody has said what waving means.

*A sentence that isn't in the glossary*, *A definition that isn't in the glossary*

### Scene 3: The language grows first

**Writer:** I need a sentence for waving. It means that a hand moves.

**Owner:** I see what it means, and I agree. Put it in the glossary.

**Runner:** Now I know the sentence. But nobody has written its code yet, so its scenario fails, and only that one.

**Narrator:** And that is the order we want. First the word, then its code, then what is built with it.

*A sentence that only the glossary has*
