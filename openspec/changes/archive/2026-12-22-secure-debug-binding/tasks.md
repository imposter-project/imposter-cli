# Secure debug binding tasks

## 1. Command and option handling

- [x] 1.1 Add `DebugHost` to `engine.StartOptions`, add the debug-listener override to `engine.EnvOptions`, and provide a shared resolver whose empty-value default is `127.0.0.1`.
- [x] 1.2 Add `--debug-host <IP>` to `imposter up` and apply it before engine provisioning, including IP validation, the without-`--debug-mode` warning and the non-loopback security warning.
- [x] 1.3 Add command tests for the default address, a custom address, an invalid address and `--debug-host` without `--debug-mode`.

## 2. Engine listener and port binding

- [x] 2.1 Construct the JDWP address from the resolved debug host with `net.JoinHostPort`, preserving the existing agent options and port 8000.
- [x] 2.2 Override only Docker's container-side debug listener to `0.0.0.0`, while binding the host-side debug port to the resolved debug host and leaving the normal mock-port binding unchanged.
- [x] 2.3 Add engine tests for empty/default, custom wildcard and IPv6 debug hosts, disabled debug mode, and separate Docker container/host addresses.

## 3. Documentation and verification

- [x] 3.1 Update the `imposter up` help text and any affected maintainer-facing documentation in this repository; do not duplicate user documentation into `docs/`.
- [x] 3.2 Run `make fmt` and the targeted command/engine test suites.
- [x] 3.3 Run `make test` and `npx openspec validate --all --strict`, then review the final diff for unrelated changes.
