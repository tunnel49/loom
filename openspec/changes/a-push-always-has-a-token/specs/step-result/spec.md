## ADDED Requirements

### Requirement: A push always has a token
The finalize job SHALL push a patch only with a token. When it is to push a patch and has none, it SHALL fail before it asks
anything of GitHub, and the run page SHALL say that the token is missing.

#### Scenario: A push without a token
- **WHEN** the patch of the step `implement` or `fix` on issue 7 of loom-e2e has passed, and `finalize open-pull-request` runs without a token
- **THEN** the job fails, the run page says that `GH_TOKEN` is missing, and GitHub gets no request, from the job or from git
