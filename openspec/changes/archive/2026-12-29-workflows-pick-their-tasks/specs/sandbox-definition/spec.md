## ADDED Requirements

### Requirement: A definition can name its image
A definition SHALL be able to name the image that its agent runs in, by the name of a file in `config/sandbox/` on loom's
`main` that holds that image by its digest. A definition that names none SHALL get the image in `config/sandbox/agent-image`.

#### Scenario: A definition that names no image
- **WHEN** a step runs whose definition names no image
- **THEN** its agent runs in the image that `config/sandbox/agent-image` holds

#### Scenario: A definition that names its image
- **WHEN** a step runs whose definition has `image: agent-image-other`, and that file holds another image than `agent-image`
- **THEN** its agent runs in that other image, and no other image is checked or pulled

#### Scenario: An image that isn't there
- **WHEN** a step's definition names an image for which `config/sandbox/` has no file
- **THEN** the prepare job fails, its log names that file, and nothing is uploaded

### Requirement: A step can have a definition for each sandbox
A step that is started in a sandbox SHALL run with the definition `config/sandbox/<step>-<sandbox>.yaml` on loom's `main`, and
what it hands back SHALL be checked against the same one. A step that is started in none SHALL run with
`config/sandbox/<step>.yaml`.

#### Scenario: A step in a sandbox
- **WHEN** the step `implement` is started in the sandbox `other`, whose definition opens other files than `implement.yaml`
- **THEN** its agent finds the files that `implement-other.yaml` opens, and no other file of the repository

#### Scenario: A patch from a step in a sandbox
- **WHEN** that step's agent changes a file that `implement-other.yaml` allows and `implement.yaml` doesn't
- **THEN** the finalize job passes the patch, and opens the pull request as for the step `implement`

#### Scenario: A sandbox that has no definition
- **WHEN** the step `implement` is started in the sandbox `missing`, and `config/sandbox/` has no `implement-missing.yaml`
- **THEN** the prepare job fails, its log names that file, and nothing is uploaded
