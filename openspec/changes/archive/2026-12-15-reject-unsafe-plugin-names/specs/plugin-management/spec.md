# Spec Delta

## ADDED Requirements

### Requirement: Invalid plugin names are rejected
Plugin names are supplied via configuration and become components of local file paths, ZIP entry names and download URLs. The CLI SHALL reject plugin names that are not composed solely of ASCII letters, digits, underscores and hyphens, and SHALL fail the operation with an error naming the invalid value.

#### Scenario: Traversal attempt rejected
- **WHEN** a configured plugin name is `../../evil`
- **THEN** the CLI rejects it with an invalid plugin name error
- **AND** no file is written outside the plugin directory
