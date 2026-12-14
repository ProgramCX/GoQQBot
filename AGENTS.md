# Working on GoQQBot

GoQQBot is a Go SDK for QQ Bot API v2. It receives events over WebSocket or Webhook and calls QQ's HTTP APIs. The module path and minimum Go version are defined in [go.mod](go.mod).

## Before editing

- Read the [README](README.md), relevant source, tests, and workflow files. Check the working tree and preserve unrelated edits.
- For Go changes, read and follow the [Go SDK development rules](.agents/rules/go-sdk.md), including the bilingual comment requirements in section 7.
- For Wiki changes, follow the [Chinese documentation style guide](wiki/STYLE.md). Keep the Wiki in Chinese and the community guides in English.
- Follow the [contributing guide](CONTRIBUTING.md) for branch names, English Conventional Commits, real-bot testing, and rebase-based review. Never rewrite shared branch history.

## QQ platform references

Use the [official QQ Bot API v2 documentation](https://bot.q.qq.com/wiki/develop/api-v2/) for platform behavior and the [official changelog](https://bot.q.qq.com/wiki/develop/api-v2/changelog.html) to check recent changes. Both are in Chinese.

For an endpoint or event change, read the specific reference page. Check the HTTP method and path, field types, IDs, permissions, limits, error codes, and subscription requirements as applicable. Link that page in the relevant guide or pull request. Compare the specification with [SDK coverage](wiki/reference/coverage.md) and existing tests. Record discrepancies between documented and observed behavior.

## Verify the change

- Format changed Go files with `gofmt`. Run `go test ./...` and `go vet ./...`. Also run `go test -race ./...` for concurrency, event handling, or connection changes.
- Test changes to QQ platform behavior with an authorized bot before submission. If access is unavailable, identify the untested cases and keep the PR in draft. Keep live credentials and private data out of commits, prompts, logs, and test fixtures.
- For documentation changes, install dependencies with `npm ci` and run `npm run docs:check` and `npm run docs:build`.
- Report what changed, which checks ran, and any remaining gaps. Follow the [security policy](SECURITY.md) for private vulnerability reports.
