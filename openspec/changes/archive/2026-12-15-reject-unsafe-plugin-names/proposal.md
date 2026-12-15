# Proposal

## Why

Plugin names arrive from command-line arguments and project configuration files, and are interpolated directly into local file paths, ZIP entry names and GitHub release download URLs. A name such as `../../evil` escapes the plugin directory when the local file path is built, writing or reading files outside `~/.imposter/plugins`. The CLI has no validation of plugin names today; such a name only fails late, if at all, with a confusing download or filesystem error.

## What Changes

- Plugin names are validated against the character set `[a-zA-Z0-9_-]+` — the same pattern already used to recognise installed plugin files — before being used to build file names.
- Invalid names fail immediately with `invalid plugin name: <value> (must match ^[a-zA-Z0-9_-]+$)` for install, uninstall and all other plugin operations, including names loaded from configuration.
- The documented `:zip`/`:jar` format suffixes continue to work: the suffix is stripped before the remaining name is validated.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `plugin-management`: a new requirement constrains the characters allowed in plugin names.

## Impact

- `internal/plugin/files.go`: new `validatePluginName` helper called from `getPluginFileName`, the choke point for all local and remote plugin file names.
- `internal/plugin/files_test.go`: new unit tests for valid, invalid and colon-suffixed names.
