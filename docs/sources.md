# Sources

What Loom's decisions lean on from outside: what we took, where we differ, and how well we know each
source. Listed are the sources that shaped a decision, not everything read; the rest is logged on
[#281](https://github.com/tunnel49/loom/issues/281). So far this covers ADRs 0016 to 0021. The
sandbox design names its own sources in [sandbox.md](sandbox.md).

**How we read them.** Claude sessions did the reading, mostly by putting questions to a model that
had the page, not by going through the text line by line. "Read" says how much was covered that way:

- **Page:** the whole page or paper, or nearly.
- **Abstract:** only the abstract.
- **Second-hand:** known from our own earlier notes, not opened again for this list.

All but the second-hand ones were opened on 2026-12-22 (What Do Additional Agents Buy? on 2026-12-23),
some as copies stored earlier.

A source here is what we use today, not a commitment to who wrote it
([ADR 0020](decisions/0020-established-practices-not-vendors/adr.md)).

## The direction

### [Hyper-Agentic Engineering](https://hyperagentic.org/) (Thoughtworks, 2026)
- **Read:** the main page. Not the pages of its six practices.
- **Took:** the direction the factory is heading: "Confidence comes from the checks an agent runs, more
  than from people reading its work." It is behind having no person pick between diffs (ADR 0018), and
  behind looking for ways to need less human code review. Our evaluation is
  [on #281](https://github.com/tunnel49/loom/issues/281#issuecomment-7849396749).
- **Agrees with us:** constraints before instructions (the sandbox; principle 5 of ADR 0017). It also
  finds test-driven development no longer particularly helpful for agents (ADR 0021).
- **We differ:** it would have each team build its own machinery "rather than relying on a predefined
  harness, spec-driven toolkit or skills framework". We use Claude Code, OpenSpec and Anthropic's
  skill-creator. It wants the pieces of autonomous work to grow; we keep changes small. And an operator
  still approves every merge (ADR 0005), because our checks aren't good enough yet.
- **Its evidence:** the authors' own experience, two experiments of a week each. No data is given.

## Agent instructions and prompts (ADRs 0016 and 0017)

### [Skill authoring best practices](https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices) (Anthropic)
- **Read:** page.
- **Took:** add only what the model doesn't already know, and write as little as does the job.
- **We differ:** it starts from evaluations: run without the skill, see what goes wrong, then write. We
  start from a specification of the outcome, and evaluate separately.
- **Its evidence:** none given. It is the vendor's advice.

### [skill-creator](https://github.com/anthropics/skills/blob/main/skills/skill-creator/SKILL.md) (Anthropic)
- **Read:** the skill's main file, not the scripts and helper files beside it.
- **Took:** the skill itself, used as it is. It also asks to explain why rather than command, and to
  keep the text lean.
- **We differ:** it drafts before it writes test prompts, and has a person review the results in each
  round. We write the specification and choose the test cases first, and don't want a person picking.
- **Its evidence:** none given.

### [The new rules of context engineering for Claude 5 generation models](https://claude.dev/blog/the-new-rules-of-context-engineering-for-claude-5-generation-models/) (Anthropic, July 2026)
- **Read:** page.
- **Took:** instructions that contradict each other do harm, and many constraints that older models
  needed can go. And design interfaces instead of giving examples: "giving examples actually constrains
  them to a certain exploration space". So the first baseline is planned without examples and without a
  prescribed report format.
- **Our own step from there:** the post says this about tools, not about reports. That a report some
  later step has to read becomes structured output, checked by the factory, is our reading of it.
- **Weighed against:** Anthropic's skill guide, which recommends examples where the quality of the output
  depends on them, since they show style and level of detail better than a description. If the reports
  turn out uneven, we add a real one from our own runs.
- **We differ:** Anthropic trimmed Claude Code's prompt. We replace it.
- **Its evidence:** the vendor's own measurement. They removed over 80% of the prompt "with no
  measurable loss on our coding evaluations", which the post doesn't describe.

### [FreeHand](https://github.com/microsoft/FreeHand) (Microsoft, December 2026; [paper](https://arxiv.org/abs/2612.02442))
- **Read:** the README and its prompt; of the paper, the abstract.
- **Took:** a thin harness and a short prompt, about 200 words, that describes the situation instead of
  listing rules.
- **We differ:** we don't use it, and our first prompt may be up to 1,000 words. It has no sandbox of its
  own.
- **Its evidence:** the authors' own benchmarks. It beats the first-party harnesses with the strongest
  models, and loses to them with weaker ones. The sandbox runs Sonnet today, so the result may not
  carry over to us.

### [What Prompts Don't Say](https://arxiv.org/abs/2505.13360) (Yang et al., Carnegie Mellon, 2025)
- **Read:** page.
- **Took:** models follow requirements less reliably as they pile up. One at a time they were met 98.7%
  of the time, and with 19 at once 85.0% (GPT-4o) and 79.7% (Llama 3.3 70B).
- **Speaks against us:** leaving a requirement out has a cost too. Accuracy on it fell by 22.6% on
  average. So "write only what the agent would get wrong" depends on knowing what it gets wrong.
- **Limits:** older models, and none of Claude's. Three tasks, none of them an agent's.

### [Evaluating AGENTS.md](https://arxiv.org/abs/2602.11988) (Gloaguen et al., ETH Zurich and LogicStar.ai, 2026)
- **Read:** page.
- **Took:** what a context file mentions gets acted on. Agents used the tool `uv` 1.6 times per task when
  the file named it, and almost never otherwise. The authors advise describing only minimal requirements.
- **Speaks against us, hardly:** in the paper's current version, files written by developers helped by
  2.4% on average, which isn't statistically significant, and not at all with Claude Code, at up to 19%
  higher cost. (An earlier version said about 4%.) Files written by a model made results slightly worse.
- **Limits:** Python only, one run per agent and task.

### Where the seven principles come from
We wrote them; no source lists them. Closest support for each:

| Principle | Support |
|---|---|
| 1. Start from the outcome | Our own choice. Anthropic's guide starts from evaluations instead |
| 2. Goal and reason, not method | skill-creator: explain why |
| 3. Everything mentioned becomes a requirement | Our wording, wider than the evidence: Evaluating AGENTS.md shows it for tools |
| 4. Only what the agent can't know or would get wrong | Anthropic's guide; What Prompts Don't Say, with the caveat above |
| 5. Leave out what the setup ensures | Our own, from how the sandbox works. Hyper-Agentic Engineering argues along the same lines |
| 6. Once, without contradictions | Anthropic's context engineering post |
| 7. Say when to stop | Our own: nobody can answer the agent during a run |

## Instructions tested on cases (ADR 0037)

### [Rewriting Their Own Rules](https://arxiv.org/abs/2612.36177) (Xiangdong Zhang, Carnegie Mellon, December 2026)
- **Read:** page, through a tool that answers questions about it, and not the supplement.
- **Took:** a flawed test favours removing a good rule. Agents rewrote their own prompts, and half of the
  problems had a wrong test. With the rule against code that only fits a test taken out, those tests kept the
  shorter prompt 40 times of 40, and correct ones 8 of 40. Its advice: delete a rule and score again. If the
  score doesn't fall, the tests won't protect that rule.
- **Also:** with one problem in ten flawed, by recalculation, correct tests kept the shorter prompt 57.8% of the
  time. We read that as: a rule that few cases touch isn't protected by correct cases either.
- **Limits:** shown on one model, gpt-5.6-luna. Claude Haiku 4.5 didn't show it, since it never proposed
  the rule. Short problems, planted flaws, and no person reviewing.
- **Ours, not the study's:** that a case must have failed a bad answer before it counts.

## Splitting the work and testing it (ADRs 0018 and 0021)

### [TDD inside the agent loop: theater or actual value?](https://martinfowler.com/articles/exploring-gen-ai/tdd-in-the-agent-loop.html) (Birgitta Böckeler, Thoughtworks, 2026)
- **Read:** page.
- **Took:** agents aren't told to work test-first. In five rounds, solutions built that way came out on
  top once, their tests caught no more, and they used about 3 to 8.5 times the tokens.
- **Limits:** the author calls it a very small sample. A model did the ranking. The token count includes
  cache reads, so it likely overstates the cost. All tasks were small and started from nothing.

### Studies of tests as the target
All came from the search on [#305](https://github.com/tunnel49/loom/issues/305#issuecomment-7866827778).
They measure whether the code is correct, not whether it is well designed.

- **[Test-Driven Development for Code Generation](https://arxiv.org/abs/2402.13521)** (Mathews and
  Nagappan, 2024). Read: abstract. Giving a model the tests along with the problem gives more correct
  code. Small single functions only.
- **[TDDev](https://arxiv.org/abs/2605.17242)** (Wan et al., 2026). Read: abstract. Acceptance tests
  made from the requirements, and fed back to the agent, raised accuracy on web applications with strong
  enough models. The abstract gives 15.5 to 23.7 points; the figures in our note on #305 are different
  ones.
- **[TDD-Agent](https://arxiv.org/abs/2608.16742)** (Yu et al., 2026). Read: page. Most of its failures
  were code that passed the agent's own tests and failed the held-out ones, which supports having a
  separate agent write the behaviour tests. **It also speaks against us:** its agent writes its own tests
  first, and still beat an agent that doesn't (78% against 61% with one model, less with two others).

### [Combining the strengths of radiologists and AI for breast cancer screening](https://pmc.ncbi.nlm.nih.gov/articles/PMC9839981/) (Leibig et al., 2022)
- **Read:** page. The second study cited for this, [Dvijotham et al.
  2023](https://doi.org/10.1038/s41591-023-02437-x), is second-hand, from
  [#306](https://github.com/tunnel49/loom/issues/306).
- **Took:** two judges that fail in different ways do better together than either alone. We used that as
  a reason to have the tests and the code written by different agents.
- **Limits:** the step from breast screening to software is ours, and two agents on the same model may
  well share blind spots. The study was paid for by the company whose product it tests, and several of
  its authors work there.

### [What Do Additional Agents Buy?](https://arxiv.org/abs/2612.28759) (Ruiz Luyten et al., University of Cambridge and Google Cloud AI Research, December 2026)
- **Read:** page, except the appendix with the cost per model, which we didn't get to see.
- **Took:** a warning about what splitting work costs. With the newest models tested, one
  well-tuned agent matched or beat every team of agents, usually cheaper and faster. On the one coding
  benchmark, SWE-bench Lite, it solved 74.3% against 72.7% (Sonnet 5) and 69.8% against 66.8% (Gemini
  3.8 Flash); only the second gap is statistically clear.
- **On how a run is split:** it speaks for one implement step for the whole change, and against one step
  per scenario, each by a fresh agent. On cost only. It advises adding agents only when a controlled
  comparison shows they help; the ways to split are to be compared on
  [#305](https://github.com/tunnel49/loom/issues/305).
- **What it doesn't cover:** whether a person can review or analyse the change, a main reason for
  splitting work at all. We found nothing on that in it; it measures tasks solved, cost and time.
- **Limits:** its coding team hands over from finding the fault to fixing it. It doesn't try steps that
  each build one scenario, or a separate agent that writes the tests. The coding tasks are fixes
  to existing Python projects. With the two older or weaker models a team could do better, on searching
  documents rather than on code.

### Our own, with no source behind it
- One implement step per Task. #305 found practitioners who recommend small slices from end to end, but
  nothing that compares ways of splitting. It is a starting point to test.
- One run at a time per repo.
- Comparing prompts on real Tasks rather than a benchmark, and the small advantage for a shorter prompt.
