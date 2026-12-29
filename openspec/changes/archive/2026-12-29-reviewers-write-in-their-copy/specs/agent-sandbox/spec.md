## ADDED Requirements

### Requirement: A reviewer can write anywhere in its copy
The agents of the Steps `review`, `review-general` and `review-with-history` SHALL be able to change, add and delete files
and folders anywhere in their copy of the repository, also in its root and in folders that hold only folders. They SHALL be
told so, and that the copy is thrown away. Only their findings SHALL leave the sandbox. They SHALL find the files that they
would find if the copy were only readable.

#### Scenario: A review that writes in its copy
- **WHEN** the agent of the Step `review` changes a file, deletes another file and a folder, adds a file in the root, and adds a folder with a file in a folder that holds only folders
- **THEN** none of it is refused, and the Step hands back its findings and nothing else

#### Scenario: The three reviewers' definitions
- **WHEN** the definition of each of the three on loom's `main` is used to review a commit that holds files at several depths, a link, an `.env` file and a key
- **THEN** it is accepted, the workspace holds `change.diff` and every file of the commit but the link, the `.env` file and the key, and every file and folder there is writable

#### Scenario: What a reviewer is told about its copy
- **WHEN** a Step whose result is findings starts its agent with the prompt on loom's `main`
- **THEN** the agent is told that it can write anywhere in its copy and that the copy is thrown away, and not that it can't change the copy

## MODIFIED Requirements

### Requirement: Only a patch leaves the sandbox
Of the files in the workspace, the step SHALL hand back only a patch of the agent's changes, with links recorded as links,
never their targets' content. A step whose result isn't a patch SHALL hand back none of them.

#### Scenario: A link to a secret file
- **WHEN** the agent creates `notes.txt -> /proxy/env`
- **THEN** the patch holds the link and its target as text, and none of the target's content

#### Scenario: A .git folder made by the agent
- **WHEN** the agent of a step whose result is a patch creates a `.git` folder or file in a folder it owns
- **THEN** the step fails before a patch is made
