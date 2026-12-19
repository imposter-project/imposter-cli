# Spec Delta

## MODIFIED Requirements

### Requirement: Native plugin files
For the `native` engine type the CLI SHALL download `plugin-<name>_<os>_<arch>.zip` for a target platform from the `imposter-go-plugins` GitHub release `v<engine version>`, extract it, and store the plugin as `plugin-<name>` (with an `.exe` suffix on Windows). The target defaults to the host OS and architecture, which callers MAY override; files for a non-host target SHALL be cached in a `<os>_<arch>` subdirectory of the engine version directory.

#### Scenario: Native plugin
- **WHEN** the user runs `imposter plugin install -t native -v 5.21.3 swaggerui` on Linux
- **THEN** the plugin archive for the current architecture is downloaded and extracted
- **AND** the plugin is stored as `plugin-swaggerui` in the `5.21.3` plugin directory

#### Scenario: Native plugin for a foreign platform
- **WHEN** the CLI needs the `swaggerui` plugin for `5.22.0` targeting Linux on amd64 while running on macOS arm64
- **THEN** `plugin-swaggerui_linux_amd64.zip` is downloaded from the `v5.22.0` release
- **AND** the extracted binary is cached under `~/.imposter/plugins/5.22.0/linux_amd64/`
- **AND** any host-platform plugin in the flat `5.22.0` directory is left untouched

### Requirement: List installed plugins
The `imposter plugin list` command (alias `ls`) SHALL print a table with columns headed `Type` and `Version`, one row per installed plugin. With `--version`/`-v` it SHALL list only that version's directory, else every version directory. Only plugin-format files SHALL be listed, including those in platform-scoped subdirectories, deduplicated by name and version; a version without a plugin directory SHALL list nothing without error.

#### Scenario: List plugins for all versions
- **WHEN** `store-redis` is installed for engine versions `4.9.0` and `4.9.1`
- **AND** the user runs `imposter plugin ls`
- **THEN** the table contains rows `store-redis | 4.9.0` and `store-redis | 4.9.1`

#### Scenario: List plugins for one version
- **WHEN** the user runs `imposter plugin list -v 4.9.1`
- **THEN** only plugins in the `4.9.1` plugin directory are listed

#### Scenario: Files not matching the engine format are ignored
- **WHEN** a plugin version directory contains a file not named in the plugin format for the selected engine type
- **THEN** that file is not listed

#### Scenario: Cross-platform copies are listed once
- **WHEN** `plugin-swaggerui` exists only in the `linux_amd64` subdirectory of the `5.22.0` native plugin directory, or in both that subdirectory and the flat directory
- **THEN** the listing for `5.22.0` shows exactly one `swaggerui` row

### Requirement: Uninstall plugins
The `imposter plugin uninstall PLUGIN_NAME...` command (aliases `rm` and `remove`) SHALL require at least one plugin name and SHALL delete each named plugin's file for the engine version given by `--version`/`-v` (default `latest`, resolved to a concrete release), together with any copies cached in platform-scoped subdirectories. A plugin that is not installed SHALL be skipped without error. The CLI SHALL log the number of plugins uninstalled, or `no plugins to uninstall` if none were removed.

#### Scenario: Uninstall an installed plugin
- **WHEN** `store-redis` is installed for engine version `4.9.1`
- **AND** the user runs `imposter plugin rm -v 4.9.1 store-redis`
- **THEN** its plugin file is deleted
- **AND** the CLI logs `1 plugin(s) uninstalled`

#### Scenario: Uninstall a plugin that is not installed
- **WHEN** the user runs `imposter plugin uninstall -v 4.9.1 not-installed`
- **THEN** the command succeeds and logs `no plugins to uninstall`

#### Scenario: No plugin names given
- **WHEN** the user runs `imposter plugin uninstall` with no arguments
- **THEN** the CLI rejects the command because at least one argument is required

#### Scenario: Platform-scoped copies are removed too
- **WHEN** `plugin-swaggerui` exists both flat and in `linux_arm64` under the `5.22.0` native plugin directory
- **AND** the user runs `imposter plugin uninstall -t native -v 5.22.0 swaggerui`
- **THEN** both files are deleted
- **AND** unrelated files in the platform subdirectory are left in place
