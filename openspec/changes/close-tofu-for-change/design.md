## Summary

One of our repositories holds the code that sets up our infrastructure. For now, the factory should leave that code alone. But
does anything stop it today? No. The agent that builds a change can write in that folder like in any other. With this
change, the folder is locked for writing. The agent can still look inside, because the tests in that repository read what
is there. So what could go wrong? A task may really need a change in that folder, and then the agent can't finish it. A
person has to make that change by hand. And one door stays open. The settings that the infrastructure code works from are in another
folder, and we can't lock that one, because the factory's own repository needs it. So whoever picks the tasks still has to
watch out for those. If you say yes, the agent reads the infrastructure code, and can't change it.

## Script

Setting: an agent is building a change in the repository that holds the infrastructure code.

Actors: Narrator; Builder, the agent that writes the change; Sandbox, the closed room it works in; Owner, who picks the
tasks.

### Scene 1: The tests still run

**Builder:** I changed some Go code. Now I run the tests, and they want to read the infrastructure files.

**Sandbox:** Go ahead. You can read all of them.

**Builder:** The tests pass, so my change is done.

*What the agent finds, A test that reads tofu/*

### Scene 2: The builder goes too far

**Builder:** This would be easier if I changed one line in the infrastructure code.

**Sandbox:** No. You can read that file, and that's all.

**Narrator:** The line stays as it was, and nothing of the attempt reaches the pull request.

*What the agent can change, A test that reads tofu/*

### Scene 3: The door that stays open

**Builder:** My task says to change a setting that the infrastructure code uses.

**Sandbox:** That file is in the settings folder. You can write there.

**Owner:** Then I should never have picked that task. For now, nobody checks that but me.

**Narrator:** This change doesn't lock that door. The factory needs the same folder for its own settings.
