## MODIFIED Requirements

### Requirement: The act job gets the image pinned on loom's main
The act job SHALL pull the image that its step's definition names by the digest recorded on loom's `main`. It SHALL log in
to the registry only to check and pull that image, and SHALL leave no login on its machine
afterwards, whether the pull succeeded or not.

#### Scenario: The pinned image
- **WHEN** the act job runs
- **THEN** it checks and pulls the image whose digest is recorded on loom's `main` for its step's definition, and no login to the registry is left on its machine

#### Scenario: The registry refuses the login
- **WHEN** the registry refuses the act job's token
- **THEN** the job fails without pulling an image, its log holds the registry's own message, and no login is left on its machine

#### Scenario: No registry token
- **WHEN** the act job is given no token for the registry
- **THEN** the job fails before it calls the registry, and its log names the missing secret
