# Tasks

## 1. Validate plugin names

- [x] 1.1 Add a `validatePluginName` helper and `^[a-zA-Z0-9_-]+$` pattern (matching the charset used to recognise installed plugin files) in `internal/plugin/files.go`
- [x] 1.2 Call it from `getPluginFileName` on the default-extension and single-extension paths, and on the name portion of colon-suffixed names, so install, uninstall and bundling all reject unsafe names before paths or URLs are built
- [x] 1.3 Add unit tests in `internal/plugin/files_test.go` for valid names, invalid names (path separators, `..`, spaces, empty) and colon-suffixed names, and verify `go test ./internal/plugin/` passes
