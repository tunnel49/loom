# organization-settings Specification

## Purpose

Says where the workflows get the values that belong to one organization, so that the code names none of them.

## Requirements

### Requirement: The sandbox takes its organization's settings from the branch `environment`
Every job of a sandboxed step SHALL take the sign-in provider and project for Google Cloud, the key its
artifacts are encrypted with and the client ID of its App from `settings.env` on the branch
`environment`, and from nowhere else.

#### Scenario: The sandbox's jobs read the branch before they sign in
- **WHEN** the workflows of the sandbox are read
- **THEN** each job that signs in to Google Cloud gets the settings from the branch `environment` first, and signs in with the provider and project they name

#### Scenario: The App that opens pull requests
- **WHEN** the workflow that opens a step's pull request is read
- **THEN** it signs in to GitHub with the client ID the settings name

#### Scenario: No key in the settings
- **WHEN** a job of a sandboxed step runs and the settings name no key for its artifacts
- **THEN** the job fails, its log names the missing setting, and it uploads nothing

### Requirement: app-setup takes its App's client ID from the branch `environment`
app-setup SHALL sign the operator in through the App whose client ID `settings.env` on the branch
`environment` names. It SHALL read and write no repository variable.

#### Scenario: app-setup's workflow
- **WHEN** the workflow of app-setup is read
- **THEN** it gets the settings from the branch `environment` before it uses the one-time code, and reads no repository variable

#### Scenario: Setting up another App
- **WHEN** app-setup is given the code of another App than its own
- **THEN** it signs the operator in through the App the settings name

#### Scenario: Setting up app-setup's own App
- **WHEN** app-setup has set up its own App
- **THEN** it changes nothing in the repository, and says which line belongs in `settings.env` on the branch `environment`

#### Scenario: No App in the settings
- **WHEN** app-setup is given the code of another App and the settings name no client ID for its own
- **THEN** it fails, its log names the missing setting, and nothing is stored
