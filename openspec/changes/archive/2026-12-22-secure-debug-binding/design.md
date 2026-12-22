# Secure debug binding design

## Context

See `proposal.md` for the motivation and `specs/mock-server-run/spec.md` for the required behaviour. `engine.BuildEnv` currently adds the JDWP agent for every engine type, while Docker publishes the mock and debug ports through the same `buildPorts` loop. Docker also has two network namespaces: the container listener must be reachable by Docker's port forwarder, but the host-side bind controls who can connect.

## Goals / Non-Goals

**Goals:**

- Make the zero value of the new debug-host setting safe for SDK callers as well as CLI users.
- Keep container listener configuration separate from Docker host publishing.
- Validate CLI input before any engine is provisioned or started.
- Preserve the existing mock-port binding and all non-debug behaviour.

**Non-Goals:**

- Changing authentication or capabilities of JDWP itself.
- Changing the normal mock listener, mock port number, or debug port number.
- Changing native-engine behaviour beyond sharing the existing debug environment construction.
- Resolving the pre-existing behaviour when the mock and debug ports are both 8000.

## Decisions

### Add a defaulted debug host to start options

Add `DebugHost` to `engine.StartOptions` and a shared resolver that returns `127.0.0.1` when the field is empty. This keeps existing SDK constructions secure without requiring every caller to populate a new field. The CLI flag defaults to the same address.

Use `net.ParseIP` for CLI validation and `net.JoinHostPort` when constructing the JDWP address, avoiding string-formatting errors for IPv6 addresses. A non-loopback address produces a warning; an invalid explicitly supplied value fails before engine provisioning. A valid `--debug-host` without `--debug-mode` is ignored with a warning.

**Alternative considered:** accepting arbitrary hostnames. This was rejected because Docker host publishing requires an IP address and consistent validation gives clearer failures.

### Separate the container listener from the host bind

Allow the environment options passed to `engine.BuildEnv` to override the debug listener host. Host JVM and native engines use the resolved `StartOptions.DebugHost`. Docker overrides only the **container** listener to `0.0.0.0`, because a container-loopback listener cannot be reached through Docker's published-port forwarding.

`buildPorts` continues to bind the normal mock port to `0.0.0.0`, but uses the resolved debug host for the debug-port binding. The existing port-collision behaviour is left unchanged.

**Alternatives considered:**

- Using one address everywhere was rejected: container loopback would break Docker debugging, while container `0.0.0.0` would not by itself restrict the host publish address.
- Binding every Docker port to the debug host was rejected because it would change the normal mock port's exposure.

### Validate and warn at the command boundary

Apply debug options at command entry, before configuration processing, version resolution or plugin provisioning; carry the resolved address on `StartOptions`. This keeps IP validation, ignored-option warnings and non-loopback warnings in one testable command helper rather than duplicating them across engines.

## Risks / Trade-offs

- [Existing remote-debug commands stop working after upgrade] → Mark the change as breaking and document the migration as adding `--debug-host 0.0.0.0` or a specific interface IP.
- [A user mistakes the warning for a security control] → State explicitly that JDWP remains unauthenticated and non-loopback binding should be used only on trusted networks.
- [Docker debugging breaks if the container listens only on loopback] → Test the container environment separately from the host port binding and retain the container wildcard listener.
- [IPv6 formatting differs from the previous IPv4-only string concatenation] → Use `net.JoinHostPort` and cover IPv4, wildcard and IPv6 formatting in unit tests.

## Migration Plan

Release the CLI with loopback as the default. Users who intentionally require remote debugging must add `--debug-host 0.0.0.0` or the desired interface IP to their existing `--debug-mode` command. No data migration is required. Rollback consists of using the previous CLI version, noting that it restores the less secure all-interface default.
