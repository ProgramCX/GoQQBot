# Contributing to GoQQBot

You can help by fixing a bug, adding support for a QQ API, improving an example, or clarifying the [documentation](wiki/README.md). Please follow our [Code of Conduct](CODE_OF_CONDUCT.md).

## Choose a starting point

Search [existing issues](https://github.com/ProgramCX/GoQQBot/issues) before opening a [new issue](https://github.com/ProgramCX/GoQQBot/issues/new/choose). For a bug, include a minimal reproduction and the SDK version. For a new QQ endpoint or event, link to the official specification. Discuss changes to public APIs before starting a large implementation.

Report vulnerabilities privately using the [security policy](SECURITY.md). Remove credentials and personal data from logs, screenshots, and sample payloads.

## Set up a working branch

Use Go 1.24.4 or later for SDK development. The documentation tools also require Node.js 22 or later and Python 3 available as `python`.

[Fork GoQQBot](https://github.com/ProgramCX/GoQQBot/fork). Replace `YOUR_USERNAME` with your GitHub username and choose a branch name that describes your change.

```sh
git clone https://github.com/YOUR_USERNAME/GoQQBot.git
cd GoQQBot
git remote add upstream https://github.com/ProgramCX/GoQQBot.git
git fetch upstream
git switch --no-track -c doc/update-wiki upstream/main
```

`origin` points to your fork. `upstream` points to ProgramCX/GoQQBot. Start each new change from a freshly fetched `upstream/main`.

| Branch prefix | Change |
| --- | --- |
| `feat/` | New functionality |
| `fix/` | Bug fix |
| `doc/` | Documentation or examples |
| `refactor/` | Internal restructuring |
| `perf/` | Performance improvement |
| `test/` | Tests |
| `ci/` | Continuous integration |
| `chore/` | Other maintenance |

## Find the relevant code

| Directory | What belongs here |
| --- | --- |
| `pkg/goqqrobot/` and `pkg/config/` | Bot lifecycle, event handling, and configuration |
| `pkg/api/` | QQ OpenAPI clients, requests, responses, and errors |
| `pkg/message/` and `shared/` | Message builders, received messages, and shared types |
| `internal/` | Implementation details used inside the SDK |
| `examples/` and `test/` | Runnable examples and test programs |
| `wiki/` | User guides and API reference |
| `docs/` | Design notes, API coverage, and test records |

## AI-assisted development

We welcome AI-assisted contributions. You are responsible for reviewing, understanding, and testing every change you submit, including generated code, comments, tests, and documentation.

Point your coding assistant to [AGENTS.md](AGENTS.md) for repository instructions and links to the official QQ API references.

- Read the full diff. Check generated API names, fields, permissions, and error codes against the QQ specification.
- Remove unrelated changes, unused helpers, debugging output, prompt fragments, and generated commentary.
- Keep credentials, private messages, and personal data out of prompts and generated files. Check the license of any third-party code you include.
- Complete the checks below before submitting your work. For changes that affect QQ behavior, test with a real bot and record what you observed. Be prepared to explain the implementation during review.

## Write Go code and comments

Follow the [Go SDK development rules](.agents/rules/go-sdk.md). Keep English explanatory comments in the source and place the Chinese translation directly below each English line. Existing Chinese-only comments may stay in Chinese. Preserve compiler directives and cgo preambles exactly.

Follow the conventions in the package you change. Format modified Go files with `gofmt`. Reuse existing types and helpers, and explain any new dependency in your pull request.

Write doc comments for exported declarations. Start with the declared name and describe behavior that callers need to know, such as ownership, cancellation, or concurrency guarantees. Use inline comments to explain a protocol quirk or a design decision. Keep the language consistent with the surrounding code and omit line-by-line narration.

Preserve public API compatibility. Pass `context.Context` through operations that support cancellation and timeouts. Wrap errors so callers can inspect them with `errors.Is` and `errors.As`. Check that goroutines exit when the bot shuts down.

## Add support for a QQ API

Check the [official QQ Bot API v2 documentation](https://bot.q.qq.com/wiki/develop/api-v2/) and the [official changelog](https://bot.q.qq.com/wiki/develop/api-v2/changelog.html). Verify the HTTP method, path, request fields, response format, and required permissions. For events, check the WebSocket intent and Webhook subscription. Identify which conversation types the feature supports.

Cover successful requests, invalid input, and QQ error responses with tests. Use synthetic credentials and sanitized fixtures. Update the relevant guide and [API coverage](wiki/reference/coverage.md). Add a runnable example when it helps explain the call sequence.

## Test before submitting

Run these checks from the repository root for every Go change.

```sh
go test ./...
go vet ./...
```

For changes to concurrency, shared state, event handling, or connection management, also run `go test -race ./...`.

### Test with a real QQ bot

Before submitting changes that affect API calls, event delivery, messages, interactions, uploads, or administration, test the affected behavior with an authorized bot. Use a test account and a group or channel where you have permission to perform the operation.

1. Start the relevant [example](wiki/examples/README.md) or your own test program using local credentials. For group operations, follow the [group test guide](examples/management/README.md).
2. Trigger the changed behavior. Check the API response and delivered events. For user-visible changes, check the result in the QQ client.
3. Record the connection mode, conversation type, client version where relevant, expected result, and actual result. Include sanitized error codes for failed calls.

If a required permission is unavailable, describe the untested behavior and open a draft for help. Keep the pull request in draft until the required checks are complete.

## Update documentation

Follow the [Wiki style guide](wiki/STYLE.md). Keep code samples and parameter tables in sync with the SDK. Run the following commands for documentation changes.

```sh
npm ci
npm run docs:check
npm run docs:build
```

Use `npm run docs:dev` to preview pages. Check changed links, headings, tables, and code blocks. Follow the [accessibility guidance](ACCESSIBILITY.md) when changing navigation or page layout.

## Prepare commits for review

Write commit messages in English using [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/). Use the form `type(scope): summary`. The scope is optional. Use `docs` for documentation commits even though the branch prefix is `doc/`.

Keep each commit focused on one change. A reviewer should be able to understand each commit on its own. Fold temporary fixes and work-in-progress commits into the changes they belong to.

### Rebase onto the latest main

Commit or stash outstanding edits first. On your own working branch, fetch the latest changes and replay your commits on top of them. Avoid merging `main` into the branch.

```sh
git fetch upstream
git rebase upstream/main
```

If Git stops at a conflict, run `git status`, resolve the affected files, stage each resolved file with `git add <path>`, and run `git rebase --continue`. Repeat until the rebase finishes. Use `git rebase --abort` to return to the branch state before the rebase.

To clean up temporary commits, run `git rebase -i upstream/main`. Use `fixup` to fold a correction into the preceding commit or `reword` to improve a message. Keep independently useful commits separate.

Review the final changes with `git log --oneline upstream/main..HEAD` and `git diff upstream/main...HEAD`. Rerun the relevant checks and repeat affected real-bot tests after resolving conflicts.

## Open a pull request

Push your working branch to your fork for the first time with `git push -u origin HEAD`. Open a pull request from that branch to `ProgramCX/GoQQBot:main`.

Keep each pull request focused on one change. Link related issues, summarize the behavior before and after the change, and include test results. Describe any compatibility impact and migration steps. Mark checks that do not apply as such.

Push new review commits with `git push`. If you rebase a branch you have already published, check that nobody else has pushed to it, then use `git push --force-with-lease origin HEAD` on your personal working branch only. If Git rejects the lease, fetch and inspect the remote changes before continuing. Never force-push to `main` or a shared branch.

### Review and merge

The [PR workflow](.github/workflows/ci.yml) checks formatting, runs Go tests and the race detector, vets packages, checks Wiki links, compiles the Go examples, and builds the documentation. It runs without bot credentials or deployment secrets. Include real-bot test results in the PR when applicable.

Maintainers use **Rebase and merge** once checks pass and review comments are resolved. Each commit becomes part of the linear history on `main` with a new commit ID. After the merge, fetch `upstream` and start your next branch from `upstream/main`.

Contributions are submitted under the project's [MIT license](LICENSE).
