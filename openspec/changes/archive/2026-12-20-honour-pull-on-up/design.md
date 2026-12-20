# Design

## Context

See proposal.md for motivation. `cmd/up.go` already maps `--pull` to `engine.PullAlways`, uses it to bypass the cached version lookup, and passes it to the engine in `engine.StartOptions.PullPolicy`. Each engine's `Restart` already copies its options with `PullPolicy` set to `engine.PullSkip`. The gap is on start:

- The docker engine provisions its image with a hard-coded `PullIfNotPresent`, and only when the provider is not yet satisfied.
- The jvm and native engines never provision on start; their providers provision lazily with `PullIfNotPresent` inside `GetStartCommand`.

The docker image provider, the JVM single-jar provider and the native provider already implement `PullAlways` (this is what `imposter engine pull --force` uses), so no provider changes are needed for them. Two exceptions are deliberate and unchanged: the single-jar provider ignores the policy when a `jvm.jarFile` override is set, and the unpacked distribution provider ignores the policy entirely and only checks that its distribution directory exists.

## Goals / Non-Goals

**Goals:**
- Every engine started by `imposter up` provisions itself using the pull policy in its start options.
- One shared definition of "how an engine is provisioned for a given policy", so the three engines cannot drift apart again.

**Non-Goals:**
- Changing provider download or pull mechanics, cache locations or version resolution.
- The `awslambda` engine (not started by `imposter up`), the sealed `unpacked` distribution (its provider ignores the policy) and `imposter bundle`.

## Decisions

### Shared `engine.EnsureProvided(provisioner, policy)` helper

A new `engine.Provisioner` interface (`Satisfied()` and `Provide(policy)`, now embedded in `engine.Provider`) and a helper with these rules:

- `PullAlways`: always call `Provide(PullAlways)`, even if the provider is already satisfied.
- Any other policy: do nothing if the provider is satisfied; otherwise call `Provide(PullIfNotPresent)`.

`PullSkip` on an unsatisfied provider still resolves the engine with `PullIfNotPresent`, because an engine cannot start without its image or binary. This matches the docker engine's existing behaviour.

Each engine's `startWithOptions` calls the helper with `options.PullPolicy` before building its container or command. Since start and restart both go through `startWithOptions`, the policy is the only thing that differs between them.

*Alternative considered:* pass the policy into each provider's `GetStartCommand` or `Satisfied` checks. Rejected because it spreads the policy logic across five provider types instead of one call site per engine.

### Shared `engine.RestartOptions(options)` helper

The three identical "copy options and set `PullSkip`" blocks in `Restart` are replaced by one helper. Restarts therefore reuse a satisfied engine without pulling again, whatever policy the mock was started with. If the engine is no longer satisfied, provisioning still runs and any failure is fatal.

### Shared `resolvePullPolicy(forcePull)` in `cmd`

`imposter up --pull` and `imposter engine pull --force` share one function that maps the flag to `PullAlways` or `PullIfNotPresent`. This keeps the two commands consistent and makes the mapping unit-testable.

### Error handling

All three engines treat a failed provision as fatal, so a failed pull terminates the process on start or restart.

## Risks / Trade-offs

- [`--pull` now needs the registry or release host to be reachable even when the engine is cached, and a failed pull stops `up`] → This is what the flag promises. Users who want to reuse the cached engine simply omit `--pull`.
- [Re-downloading a native binary or JVM JAR over the cached file while another mock is running from it] → The same risk already exists with `imposter engine pull --force`. The JVM JAR is downloaded to a temporary file first and then moved into place, and the native archive is likewise downloaded to a temporary file before being moved; however, the extracted native binary is written directly over the cached binary, so a running mock can observe a partially extracted file.
- [Docker integration test depends on Docker Hub] → The docker `--pull` test checks the registry first and skips if it cannot pull (for example, under rate limiting), rather than aborting the test binary through the engine's fatal error.
