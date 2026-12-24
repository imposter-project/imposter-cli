## Context

See `proposal.md` for the motivation. The Docker jobs currently run for pushes to `develop` and version tags, with non-tag builds falling back to the `beta` version and tag. Dependabot has three updates blocks targeting `develop`. No worktree has `develop` checked out, and there is no local `develop` branch; `origin/develop` exists and is behind `origin/main`.

## Goals / Non-Goals

**Goals:**

- Make Docker image publishing exclusively tag-driven while preserving versioned and `latest` tags for releases.
- Move every Dependabot ecosystem to `main` before removing the branch.
- Delete only the exact local and `origin` `develop` refs after validation.

**Non-Goals:**

- Changing the CLI, release versioning, or the GoReleaser snapshot behaviour.
- Deleting branches merely because their names contain `develop`, including the current `develop-needed` branch and Dependabot branch names.
- Publishing the configuration edits or merging them into `main` without separate authorisation.

## Decisions

- Use a tag-only condition for `docker-build`; `docker-manifest` already depends on that job and therefore remains tag-only transitively. Replace the non-tag `beta` fallbacks with direct tag-derived values so no beta publishing path remains.
- Set `target-branch: "main"` in all three Dependabot updates blocks. This avoids leaving automation pointed at a deleted branch.
- Delete the remote branch with an explicit `git push origin --delete develop`, then remove any remaining local or remote-tracking ref and verify with `git ls-remote` and `git branch -a`.

## Risks / Trade-offs

- [Consumers of the beta image lose their update path] → Use a versioned release tag or `latest`; the beta tag itself is not deleted from Docker Hub by this change.
- [Deleting the remote branch could discard unique work] → Verify that `origin/develop` has no commits absent from `origin/main` and that no worktree uses it immediately before deletion.
- [Dependabot could open PRs against a removed branch] → Retarget and validate all three blocks before deletion.

## Migration Plan

Apply and validate the automation edits, then delete the exact branch refs. If the branch must be restored, recreate it from the desired commit and revert the automation edits; previously published beta images are not removed by this rollback.
