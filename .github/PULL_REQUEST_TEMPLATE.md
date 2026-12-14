## Summary

<!-- What changed, why, and which issues does this address? -->

## Change type

- [ ] Bug fix
- [ ] New feature or QQ API support
- [ ] Performance improvement or refactoring
- [ ] Documentation or examples
- [ ] Other

## Verification

<!-- List the commands you ran and the results. Mark unrelated checks N/A. -->

- [ ] Formatted modified Go files with gofmt and reviewed code comments.
- [ ] Updated relevant tests and ran `go test ./...` and `go vet ./...`.
- [ ] Ran `go test -race ./...` for concurrency, event, or connection changes.
- [ ] Updated affected guides and examples and ran `npm run docs:check` and `npm run docs:build`.

### Real QQ bot testing

<!-- Required for QQ platform changes. For unrelated changes, replace the table with N/A.
If permissions block a test, keep this PR in draft and describe what remains unverified. -->

| Item | Result |
| --- | --- |
| QQ client, version, and OS | |
| Connection mode and conversation type | |
| Action or event tested | |
| Expected and observed results | |
| Untested cases or permission limits | |

## AI-assisted development

<!-- Select one. -->

- [ ] I did not use AI coding tools for this change.
- [ ] I used AI coding tools and reviewed, understood, and tested the resulting changes, including real bot testing where applicable.

## Compatibility and final review

<!-- Describe any breaking changes and migration steps. -->

- [ ] I rebased my branch onto the latest `upstream/main` and reran the relevant checks.
- [ ] My commits use English Conventional Commits messages and are ready for **Rebase and merge**.
- [ ] I reviewed the full diff against the [contribution guide](https://github.com/ProgramCX/GoQQBot/blob/main/CONTRIBUTING.md).
- [ ] I removed credentials, private data, and temporary debugging files.
