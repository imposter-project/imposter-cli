# workspace-management Specification

## Purpose
`imposter workspace` (alias `ws`) manages named workspaces within a mock configuration directory. A workspace records which remote deployment target a directory of mocks is deployed to, and one workspace per directory can be marked active so that `imposter remote` commands know which workspace to operate on.

## Requirements

### Requirement: Workspace directory selection
The `workspace` command and its subcommands (`new`, `list`, `select`, `show`, `delete`) SHALL operate on the directory given by the `-w`/`--workspace` flag, and SHALL use the current working directory when the flag is not given. The command SHALL also be available under the alias `ws`.

#### Scenario: Default to working directory
- **WHEN** the user runs `imposter workspace list` without `-w`
- **THEN** workspaces stored for the current working directory are listed

#### Scenario: Explicit directory and alias
- **WHEN** the user runs `imposter ws list -w /path/to/mocks`
- **THEN** workspaces stored for `/path/to/mocks` are listed

### Requirement: Workspace metadata storage
The CLI SHALL store workspace metadata as JSON in `.imposter/workspaces.json` within the workspace directory, recording each workspace's name and remote type and the name of the active workspace. The `.imposter` directory SHALL be created if it does not exist.

#### Scenario: Metadata file written
- **WHEN** the user runs `imposter workspace new staging` in a directory without an `.imposter` directory
- **THEN** the `.imposter` directory is created
- **AND** `.imposter/workspaces.json` records a workspace named `staging`

### Requirement: Create a workspace
`imposter workspace new WORKSPACE_NAME` SHALL require exactly one argument and SHALL create a workspace with that name, logging `created workspace '<name>'`. Workspace names MUST match the pattern `[a-zA-Z0-9_-]+`; any other name SHALL cause a fatal error and no workspace SHALL be created. A newly created workspace SHALL have the remote type `mockscloud`. If a workspace with the given name already exists, the command SHALL succeed without creating a duplicate or modifying the existing workspace.

#### Scenario: Create a workspace
- **WHEN** the user runs `imposter workspace new staging`
- **THEN** a workspace named `staging` with remote type `mockscloud` is stored
- **AND** the CLI logs `created workspace 'staging'`

#### Scenario: Invalid workspace name
- **WHEN** the user runs `imposter workspace new "my workspace"`
- **THEN** the CLI exits with a fatal error stating that the workspace name does not match the pattern `[a-zA-Z0-9_-]+`

#### Scenario: Existing workspace name
- **WHEN** a workspace named `staging` exists and the user runs `imposter workspace new staging`
- **THEN** the command succeeds and only one workspace named `staging` exists

### Requirement: First workspace becomes active
When a workspace is created in a directory that has no existing workspaces, the CLI SHALL make it the active workspace. Creating further workspaces SHALL NOT change the active workspace.

#### Scenario: First workspace
- **WHEN** the user runs `imposter workspace new alpha` in a directory with no workspaces
- **THEN** `alpha` becomes the active workspace

#### Scenario: Subsequent workspace
- **WHEN** `alpha` is active and the user runs `imposter workspace new beta`
- **THEN** `alpha` remains the active workspace

### Requirement: List workspaces
`imposter workspace list` (alias `ls`) SHALL print a table with `Workspace` and `Status` columns containing one row per workspace, with the status `active` shown against the active workspace and left blank for the others. When there are no workspaces the table SHALL contain only the header.

#### Scenario: List with an active workspace
- **WHEN** workspaces `alpha` (active) and `beta` exist and the user runs `imposter workspace ls`
- **THEN** the table shows `alpha` with status `active` and `beta` with an empty status

### Requirement: Select the active workspace
`imposter workspace select WORKSPACE_NAME` SHALL require exactly one argument, SHALL set the named workspace as the active workspace and SHALL log `set active workspace to '<name>'`. If no workspace with that name exists, the CLI MUST exit with a fatal error containing `no such workspace: <name>` and SHALL leave the active workspace unchanged.

#### Scenario: Select an existing workspace
- **WHEN** workspace `beta` exists and the user runs `imposter workspace select beta`
- **THEN** `beta` becomes the active workspace

#### Scenario: Select an unknown workspace
- **WHEN** the user runs `imposter workspace select nope` and no workspace `nope` exists
- **THEN** the CLI exits with a fatal error containing `no such workspace: nope`

### Requirement: Show the active workspace
`imposter workspace show` SHALL print `Active workspace: <name>` followed by `Remote provider: <type>` for the active workspace. If the workspace's remote cannot be loaded, the remote provider SHALL be shown as `unknown`. When there is no active workspace the CLI SHALL print `No active workspace`.

#### Scenario: Active workspace shown
- **WHEN** `alpha` is active with remote type `mockscloud` and the user runs `imposter workspace show`
- **THEN** the output is `Active workspace: alpha` and `Remote provider: mockscloud`

#### Scenario: No active workspace
- **WHEN** no workspace is active and the user runs `imposter workspace show`
- **THEN** the output is `No active workspace`

### Requirement: Delete a workspace
`imposter workspace delete WORKSPACE_NAME` SHALL require exactly one argument, SHALL remove the named workspace from the workspace metadata and SHALL log `deleted workspace '<name>'`. Deleting the active workspace SHALL be permitted and SHALL leave the directory with no active workspace. If the workspace does not exist, the CLI MUST exit with a fatal error containing `workspace '<name>' does not exist`.

#### Scenario: Delete the active workspace
- **WHEN** `alpha` is the active workspace and the user runs `imposter workspace delete alpha`
- **THEN** `alpha` is removed
- **AND** `imposter workspace show` subsequently prints `No active workspace`

#### Scenario: Delete an unknown workspace
- **WHEN** the user runs `imposter workspace delete alpha` and no workspace `alpha` exists
- **THEN** the CLI exits with a fatal error containing `workspace 'alpha' does not exist`
