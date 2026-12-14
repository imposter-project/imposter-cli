# plugin-management Specification

## Purpose
Install, list and uninstall Imposter engine plugins, and maintain a list of default plugins. Plugins are downloaded per engine version into a local plugin directory so that they can be loaded by the engine; default plugins are recorded in the global CLI configuration so that they are installed automatically for future engine versions when a mock is started.

## Requirements

### Requirement: Plugin command group and engine type
The CLI SHALL provide an `imposter plugin` command group with `install`, `list` and `uninstall` subcommands, and SHALL accept a persistent `--engine-type`/`-t` flag on the group that applies to every subcommand. The engine type SHALL otherwise be selected in the same way as for other engine commands, defaulting to `docker`; for `install` and `uninstall` a `--version` of `5` or above SHALL imply the `native` engine type when no engine type is configured.

#### Scenario: Engine type flag on a subcommand
- **WHEN** the user runs `imposter plugin install -t native swaggerui`
- **THEN** the plugin is installed using the native engine plugin format

#### Scenario: Version implies native engine
- **WHEN** the user runs `imposter plugin install -v 5 swaggerui` with no engine type configured
- **THEN** the plugin is installed for the native engine

### Requirement: Per-engine-version plugin storage
The CLI SHALL store plugins in a directory per engine version, `~/.imposter/plugins/<engine version>/` by default, where `<engine version>` is the resolved engine version (aliases such as `latest`, `4` and `5` are first resolved to a concrete release). The base directory SHALL be overridable with the `plugin.baseDir` setting, and the `plugin.dir` setting, when set, SHALL be used as the plugin directory for every engine version. Missing directories SHALL be created.

#### Scenario: Default plugin directory
- **WHEN** the user runs `imposter plugin install -t docker -v 4.9.1 store-redis`
- **THEN** the plugin file is written to `~/.imposter/plugins/4.9.1/imposter-plugin-store-redis.jar`

#### Scenario: Fixed plugin directory
- **WHEN** the `plugin.dir` setting is `/opt/plugins`
- **AND** the user installs a plugin for any engine version
- **THEN** the plugin file is written to `/opt/plugins`

### Requirement: Plugin file naming and download source
For all engine types other than `native`, the CLI SHALL download plugins from the `imposter-jvm-engine` GitHub release `v<engine version>` and store them as `imposter-plugin-<name>.jar`; a plugin name suffixed with `:zip` (or `:jar`) SHALL select that file extension instead, and any other `:` suffix SHALL be rejected with a `no matching plugin extension found` error. For the `native` engine type the CLI SHALL download `plugin-<name>_<os>_<arch>.zip` from the `imposter-go-plugins` GitHub release `v<engine version>`, extract it, and store the plugin as `plugin-<name>` (with an `.exe` suffix on Windows).

#### Scenario: JVM plugin with zip extension
- **WHEN** the user runs `imposter plugin install -t docker -v 4.9.1 js-graal:zip`
- **THEN** `imposter-plugin-js-graal.zip` is downloaded and stored in the `4.9.1` plugin directory

#### Scenario: Invalid extension suffix
- **WHEN** the user runs `imposter plugin install -t docker test:invalidext`
- **THEN** the CLI exits with an error stating that no matching plugin extension was found

#### Scenario: Native plugin
- **WHEN** the user runs `imposter plugin install -t native -v 5.21.3 swaggerui` on Linux
- **THEN** the plugin archive for the current architecture is downloaded and extracted
- **AND** the plugin is stored as `plugin-swaggerui` in the `5.21.3` plugin directory

### Requirement: Install named plugins
The `imposter plugin install [PLUGIN_NAME...]` command SHALL install each named plugin for the engine version given by `--version`/`-v` (default `latest`, resolved to a concrete release). A plugin whose file already exists SHALL NOT be downloaded again. On success the CLI SHALL log the number of plugins installed. Unless `--save-default` is passed, the CLI SHALL print a note that the plugins were installed only for that engine version and have not been saved as default plugins, mentioning the `--save-default (-d)` flag.

#### Scenario: Install a named plugin
- **WHEN** the user runs `imposter plugin install -v 4.9.1 store-redis`
- **THEN** the plugin is downloaded if not already present
- **AND** the CLI logs `1 plugin(s) installed`
- **AND** a note explains that the plugin is installed only for engine version `4.9.1`

#### Scenario: Plugin already installed
- **WHEN** the requested plugin file already exists for the engine version
- **THEN** no download takes place

### Requirement: Unknown plugins fail installation
If downloading a plugin fails, for example because no such plugin exists in the release, the CLI SHALL stop and exit with an error of the form `error ensuring plugin <name>: ...` that includes the download URL and HTTP status code.

#### Scenario: Plugin not found in the release
- **WHEN** the user runs `imposter plugin install -v 4.9.1 does-not-exist`
- **THEN** the CLI exits with an error naming the plugin `does-not-exist` and reporting the download status code (such as 404)

### Requirement: Saving and removing default plugins
The CLI SHALL record default plugins in the top-level `plugins` list of `config.yaml` in the global CLI configuration directory (`~/.imposter`). `imposter plugin install --save-default`/`-d` SHALL, after installing the named plugins, add any not already present to that list without duplicates, preserving other settings in the file. `imposter plugin uninstall --remove-default`/`-d` SHALL remove the named plugins from that list. When the file is rewritten, any plugins under the deprecated `default.plugins` key SHALL be merged into `plugins` and the deprecated key emptied. Failure to update the default list SHALL be logged as a warning and SHALL NOT fail the command.

#### Scenario: Save a plugin as default
- **WHEN** the user runs `imposter plugin install -d store-redis`
- **THEN** `store-redis` is installed
- **AND** `~/.imposter/config.yaml` contains `store-redis` in its `plugins` list
- **AND** the CLI logs that 1 plugin was added to the default list

#### Scenario: Saving an existing default
- **WHEN** `store-redis` is already in the default list
- **AND** the user runs `imposter plugin install -d store-redis`
- **THEN** the default list is unchanged

#### Scenario: Remove a plugin from defaults
- **WHEN** the user runs `imposter plugin uninstall -d store-redis`
- **THEN** `store-redis` is removed from the `plugins` list in `~/.imposter/config.yaml`

### Requirement: Install configured plugins
When `imposter plugin install` is run without plugin names, the CLI SHALL install every plugin listed in the `plugins` setting of the CLI configuration (for example the global configuration file or the `IMPOSTER_PLUGINS` environment variable), together with any listed under the deprecated `default.plugins` key, which SHALL produce a deprecation warning. Entries containing commas SHALL be split into separate plugin names and duplicates SHALL be removed. If no plugins are configured, the CLI SHALL log `no plugins to install`.

#### Scenario: Install configured plugins
- **WHEN** the global configuration file lists `plugins: [store-redis]`
- **AND** the user runs `imposter plugin install`
- **THEN** `store-redis` is installed for the resolved engine version

#### Scenario: No configured plugins
- **WHEN** no plugins are configured
- **AND** the user runs `imposter plugin install`
- **THEN** the CLI logs `no plugins to install`

#### Scenario: Deprecated key
- **WHEN** the configuration lists plugins under `default.plugins`
- **THEN** those plugins are included
- **AND** the CLI warns that `default.plugins` is deprecated in favour of top-level `plugins`

### Requirement: Auto-install configured plugins on startup
When `imposter up` starts a mock with the `--install-default-plugins` flag enabled (the default), the CLI SHALL install any missing configured plugins, including those listed in the `plugins` key of the mock directory's project configuration file, for the resolved engine version before starting the engine. This SHALL apply to the `docker`, `docker-distroless`, `jvm` and `native` engine types and SHALL NOT apply to `docker-all`, `unpacked` or `awslambda`. A failure to install a plugin SHALL stop the command with an error.

#### Scenario: Missing plugin installed before start
- **WHEN** `imposter-project.yaml` in the mock directory lists `plugins: [store-redis]`
- **AND** the user runs `imposter up -t docker` and the plugin is not installed for the resolved engine version
- **THEN** the plugin is downloaded before the mock starts

#### Scenario: Auto-install disabled
- **WHEN** the user runs `imposter up --install-default-plugins=false`
- **THEN** no plugins are installed before the mock starts

### Requirement: Uninstall plugins
The `imposter plugin uninstall PLUGIN_NAME...` command (aliases `rm` and `remove`) SHALL require at least one plugin name and SHALL delete each named plugin's file for the engine version given by `--version`/`-v` (default `latest`, resolved to a concrete release). A plugin that is not installed SHALL be skipped without error. The CLI SHALL log the number of plugins uninstalled, or `no plugins to uninstall` if none were removed.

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

### Requirement: List installed plugins
The `imposter plugin list` command (alias `ls`) SHALL print a table whose columns are headed `Type` and `Version`, with one row per installed plugin giving the plugin name in the first column and the engine version in the second. With `--version`/`-v` it SHALL list only plugins in that engine version's directory, using the value verbatim without alias resolution; otherwise it SHALL list plugins across every engine version directory. Only files matching the plugin naming format for the selected engine type SHALL be listed, and version directories that cannot be read SHALL be skipped.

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
