## Summary

<!-- Describe what this PR changes and why. -->

## Related Issue

<!-- Closes #... -->

## Type of Change

- [ ] Bug fix
- [ ] New feature
- [ ] Documentation / Wiki
- [ ] Refactoring / Maintenance

## Verification & Quality Checklist

- [ ] Target branch is `dev`
- [ ] `go test ./...` and `go vet ./...` pass without errors or warnings
- [ ] `cd frontend && npm test && npm run build` passes cleanly
- [ ] `wails build` succeeds (required when Go code, `app.go`, or Wails bindings change)
- [ ] All new or updated UI strings are added symmetrically to `frontend/src/lang/de.json` and `frontend/src/lang/en.json`
- [ ] Source and test files remain ≤ 400 lines; Go tests are placed in `tests/` (`package tests`)
- [ ] Security rules respected (no plaintext secrets, strict `known_hosts`, `shellQuote(...)` for remote commands, POSIX `path` for Linux paths)
