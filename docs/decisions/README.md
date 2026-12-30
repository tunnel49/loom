# Decisions

Read this list when you design a Change, before you choose anything. Each line says when a decision
applies and what it is. Open a record when its line fits your Change. Agents that build a Change don't
need this folder: what matters to them is written in the Change
([0023](0023-decisions-are-read-at-design/adr.md)).

**Provisional** marks a choice made to move on, without trying it or comparing the options. It holds like
any other, but nobody has checked that it is the best one.

## Who may do what
- **Letting someone start an agent, or trusting an issue's text:** Admin or Maintain on the repo; for the sandbox's Steps, Write in loom is enough. [0007](0007-operators-role/adr.md)
- **Filing a Task, or changing which Tasks the factory starts:** in loom, only those it made from a Story, or that somebody on a list filed. [0040](0040-only-tasks-from-a-story-start/adr.md)
- **Making a repo, or opening one to outsiders:** repos are public, and only collaborators open issues and pull requests. Actions logs are public too. [0002](0002-public-repos-collaborator-only/adr.md)
- **Adding a workflow that changes settings or holds a strong credential:** started by hand in loom, approved per run, with a GitHub App of its own. [0006](0006-privileged-operator-flows/adr.md)
- **Asking for approval of such a run:** a read-only Plan shows what will change first, and Apply stops if the result differs. [0012](0012-plan-before-approval/adr.md)
- **Creating a GitHub App or changing its permissions:** its manifest in `apps/` is the source. [0009](0009-apps-from-manifests/adr.md)
- **Letting an agent write a workflow, or a change that needs workflow lines:** no workflow of the factory's runs before a person has looked at it, so those lines are written by hand for now. [0031](0031-workflows-wait-for-a-person/adr.md)
- **Provisional. Using the Claude credential:** the subscription's token, one organization secret. [0003](0003-claude-credential/adr.md)
- **Provisional. Choosing what pays for a Step's agent:** the reviewers use the plan's monthly API credits while there are any, and all else the subscription. [0045](0045-provisional-reviewers-use-the-api-credits/adr.md)

## Issues, pull requests and names
- **Merging a factory pull request:** the merge agent does it, once an operator approved the head commit and ci passed on it. [0005](0005-merge-approved-prs/adr.md)
- **Merging a factory pull request without an approval, or adding a repo where that happens:** an App that only merges does it, in the repos on loom's list. [0026](0026-an-app-merges-in-factory-repos/adr.md)
- **Writing a pull request, or changing how merges work:** squash merges, with a Conventional Commit title and description. [0011](0011-conventional-squash-merges/adr.md)
- **Changing issue types or the GitHub Project:** both are declared in Tackler. loom only puts issues on the Project. [0008](0008-planning-as-code/adr.md)
- **Getting issues or pull requests onto the Project:** intake adds them without approval. An issue is In progress while an open pull request closes it, and a pull request's Status follows its draft state. [0013](0013-intake/adr.md)
- **Naming a workflow, script, environment, App or label:** after its role; only Loom is a product name. [0010](0010-role-names/adr.md)
- **Adding a YAML file:** it ends in `.yaml`. [0014](0014-yaml-extension/adr.md)

## How the factory works
- **Choosing what starts and connects the factory's Steps, or waiting for something:** Temporal keeps track of a Change, and GitHub stays the record. The agents that run today still go through GitHub alone. [0022](0022-temporal-runs-the-factory/adr.md)
- **Adding a Step, or a way to start one:** a Temporal Flow runs it, and a form or a label starts the Flow, never the Step. [0030](0030-every-step-runs-in-a-flow/adr.md)
- **Naming a Temporal workflow, or keeping two from working in one repo at once:** a build is named after its issue, and holds a lock named after its repo. [0035](0035-a-lock-in-temporal-keeps-one-build-per-repo/adr.md)
- **Showing what the factory did, or adding a Flow or Step that should show:** its Flows send it to Grafana Cloud as it ends. [0039](0039-runs-are-sent-to-grafana-cloud/adr.md)
- **Provisional. Giving product repos an agent workflow:** they call loom's, and don't copy it. [0004](0004-reusable-workflows/adr.md)
- **Provisional. Splitting a run into Steps, writing its tests, or running several at once:** one run is one Task, built in one implement Step as a start, with tests by a separate agent, and one run at a time per repo. [0021](0021-one-step-per-task/adr.md)
- **Choosing the sandbox a build runs in, or starting a build:** whoever starts it can name a build workflow, which beats the issue's text. [0046](0046-the-starter-names-the-build-workflow/adr.md)
- **Running a container in the sandbox:** gVisor with DirectFS off. [0015](0015-gvisor-directfs-off/adr.md)
- **Adding a guard to the sandbox, or acting on a security review of it:** a narrow list of what is allowed, and never a list of what is forbidden. [0027](0027-allow-lists-not-block-lists/adr.md)
- **Limiting what a Step may change inside a file, or what its result must show:** a rule in CEL in the Step's definition. [0033](0033-checks-are-rules-in-cel/adr.md)
- **Writing Go code, or a check of its tests:** a test runs every changed line, and nothing exempts one. [0041](0041-every-changed-line-is-run-by-a-test/adr.md)
- **Formatting code, or having a Step tidy up what an agent wrote:** the factory doesn't, since its agents already do. [0042](0042-the-factory-does-not-format-code/adr.md)
- **Adding a hook that does some of an agent's work, such as running its tests:** only when the logs show what it saves or catches. [0043](0043-a-hook-earns-its-place/adr.md)
- **Publishing or pulling a container image:** GitHub's registry for now, and Google's later. [0028](0028-images-in-githubs-registry/adr.md)

## What agents are told, and how we choose
- **Changing an agent's system prompt or harness:** our own prompt, in Claude Code. [0016](0016-own-prompt-in-claude-code/adr.md)
- **Telling the factory's agents something about a repository:** in its `FACTORY.md`; they never get `CLAUDE.md`. [0024](0024-factory-agents-get-factory-md/adr.md)
- **Giving an agent its Task where Tasks are signed:** the title, the text and the Change come from the signed copy, and nothing from the issue. [0044](0044-a-signed-task-is-built-from-its-copy/adr.md)
- **Provisional: giving an agent its task, or something more to know about it, where Tasks aren't signed:** its issue names the OpenSpec Change, and the agent gets that Change's text, and its specs as files to run. [0029](0029-provisional-the-agent-can-run-its-scenarios/adr.md)
- **Writing instructions for an agent:** start from a specification of the outcome, and write as little as does the job. [0017](0017-instructions-from-a-specification/adr.md)
- **Adding or changing an agent's instructions, or checking that they work:** behaviour cases say what they must achieve, and golden cases show what a change to them changed. [0032](0032-instructions-are-tested-on-cases/adr.md)
- **Provisional. Adding a reviewer, or choosing the model of a Step:** a review fails when its model refuses, and the other Steps go on with an older one. [0038](0038-provisional-a-review-keeps-its-model/adr.md)
- **Comparing prompts, models or ways of working:** on real Tasks, blind, and no person picks. [0018](0018-compare-on-real-work/adr.md)
- **Depending on a tool, vendor or method:** use established practices, and expect to replace the product. [0020](0020-established-practices-not-vendors/adr.md)
- **Deciding something, or looking for why it was decided:** records are read at design time and stay short. [0023](0023-decisions-are-read-at-design/adr.md)

## Writing a record
A record is for a choice that a later Change would otherwise have to make again. That includes a "no".
It holds one decision, so that it can be replaced alone, in about 200 words at most:

```markdown
# <The decision, as a statement>

**Decided:** <what holds from now on>

**For your Change**
- <what someone designing a Change has to do or leave alone>

**Turned down**
- <option>: <the reason, in a line>

**Look again when** <what would change the answer>

**Evidence:** <date; what was tried, and a link to evidence.md if there is more>
```

- **Each decision has a folder, `NNNN-short-title/`,** with the record in `adr.md`.
- **Research goes in `evidence.md` beside it,** if there is any: what was tried, what was found and what
  wasn't tested. It is opened only to question the decision. What an outside source contributed goes in
  [sources.md](../sources.md).
- **A choice made without trying it or comparing the options is marked "Provisional".** The word comes first
  in the title and in the list, and after the number in the folder's name: `NNNN-provisional-short-title/`.
  "Look again when" names something that will be noticed, and "Evidence" says that there is none and why the
  choice couldn't wait. Once it has been evaluated, a new record without the word replaces it, also when the
  answer is the same. An older record that gets the mark keeps its folder's name, so that links work.
- **Its line goes in the list,** starting with when it applies, in the words of someone who doesn't know
  the decision exists.
- **A changed decision is a new record.** The old one gets a first line that links to the new one, and
  leaves the list. Its text stays as it was.
