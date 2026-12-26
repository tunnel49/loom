## Summary

The factory's agents work in a sandbox, and three jobs run it. Each job has its own tests. But do they work together, on our own
code? Today we find that out after a change is merged, and once that broke the factory for six hours. What changes is that an
ordinary test runs all three in a row, before anyone is asked to approve. Does it need our keys? No. Claude and Google are
played by stand-ins, as in our other tests. So what could go wrong? A stand-in is kinder than the real thing, so a missing
permission still shows only after the merge, in the run that we keep there. If you say yes, a sandbox that can't do its job turns
the pull request red.

## Script

Setting: a pull request changes how the sandbox checks a patch.

Actors: Narrator; Prepare, who packs the code; Agent, who works on it; Finalize, who checks the result.

### Scene 1: It works

**Prepare:** Here is loom's own code, packed.

**Agent:** I added one line to the readme.

**Finalize:** One line, in the file you were allowed to change. Accepted.

**Narrator:** The check is green. Nobody used a real key.

*The trial on loom's own commit. The trial without secrets*

### Scene 2: It doesn't

**Agent:** I added one line to the readme.

**Finalize:** I can't read this repository. I refuse the patch.

**Narrator:** The patch was fine, and the checker was broken. Last time, we learned that on main. Now the pull request is red,
and nobody has approved it yet.

*The trial on loom's own commit*
