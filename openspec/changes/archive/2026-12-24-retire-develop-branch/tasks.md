## 1. Automation updates

- [x] 1.1 Make `docker-build` run only for version-tag pushes, remove the beta version and tag fallbacks, and preserve versioned and `latest` release tags.
- [x] 1.2 Set the GitHub Actions, Go module and npm Dependabot `target-branch` values to `main`.

## 2. Verification

- [x] 2.1 Validate the workflow and Dependabot YAML, check that no beta or `develop` publishing references remain, and run `npx openspec validate --all --strict --no-interactive`.
- [x] 2.2 Run the relevant repository tests and review the final diff for unrelated changes.

## 3. Branch retirement

- [x] 3.1 Recheck that `origin/develop` has no unique commits and is not checked out in a worktree; delete the local branch if present and delete `origin/develop`.
- [x] 3.2 Remove any remaining remote-tracking ref and verify that the exact `develop` branch is absent locally and on `origin`.
