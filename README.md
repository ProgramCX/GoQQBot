# GoQQBot

[English](README.md) · [简体中文](README_CN.md)

![Go 1.24.4+](https://img.shields.io/badge/Go-1.24.4%2B-00ADD8?logo=go) [![MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

GoQQBot is a Go SDK for the QQ Bot API v2. Bots can receive events over WebSocket or via webhooks and use the same methods to reply to direct, group, and channel messages.

Backend services can also use the SDK to manage groups, channels, and bots without subscribing to events.

[Documentation (Chinese)](https://programcx.github.io/GoQQBot/) · [Quick start](wiki/getting-started/quick-start.md) · [API coverage](wiki/reference/coverage.md)

## Installation

GoQQBot requires Go 1.24.4 or later. To add it to your project, run the following command from the root of your Go module.

```sh
go get github.com/ProgramCX/GoQQBot
```

## Quick start

This bot listens for messages over WebSocket and greets users who send `/hello` in a direct message or group chat.

### Configure the bot

Sign in to the [QQ bot dashboard](https://q.qq.com/qqbot/dashboard/) and select WebSocket as the connection mode. Create `config.yaml` in your project root and replace `your-app-id` and `your-app-secret` with your bot's AppID and AppSecret.

```yaml
bot:
  appId: "your-app-id"
  appSecret: "your-app-secret"
connection:
  mode: websocket
  websocket:
    intents:
      - GROUP_AND_C2C_EVENT
```

The `GROUP_AND_C2C_EVENT` intent subscribes the bot to direct messages and group messages that mention it. The [event subscription reference](wiki/getting-started/events/intents.md) lists the intents for other events.

To receive events at a public HTTPS endpoint instead, follow the [webhook setup guide](wiki/getting-started/events/webhook.md).

### Register the command handler

Save the following code as `main.go` alongside `config.yaml`. The bot registers the same `hello` handler for both message types. When the handler calls `ctx.ReplyText`, the SDK sends the reply to the conversation where the command originated.

```go
package main

import (
	"log"

	"github.com/ProgramCX/GoQQBot/pkg/goqqrobot"
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func main() {
	bot, err := goqqrobot.NewBot("config.yaml", nil)
	if err != nil {
		log.Fatal(err)
	}

	hello := func(ctx *types.Context) error {
		if len(ctx.Args) == 0 {
			return ctx.ReplyText("Usage: /hello name")
		}
		return ctx.ReplyText("Hello, " + ctx.Args[0])
	}
	bot.OnCommand("hello", message.C2C_MESSAGE_CREATE, hello)
	bot.OnCommand("hello", message.GROUP_AT_MESSAGE_CREATE, hello)

	if err := bot.StartWithGracefulShutdown(); err != nil {
		log.Fatal(err)
	}
}
```

### Run the bot and check the response

Start the bot from your project root.

```sh
go run .
```

In QQ, send `/hello A` directly to the bot. To try the same command in a test group, mention the bot at the start of the message. In either case, the bot replies with `Hello, A`. If you omit the name, it replies with `Usage: /hello name`.

## Implemented features

> [!NOTE]
> **QQ API support:** GoQQBot implements the changes listed under December 18, 2026. In [live tests](examples/suggestions/README.md), Markdown suggestions, both streaming flows, and replies to bot join events worked as expected. QQ returned `40034027` when the bot replied to changes in the group’s message reception settings. See the [QQ Bot API v2 changelog](https://bot.q.qq.com/wiki/develop/api-v2/changelog.html) and the [API coverage matrix](wiki/reference/coverage.md) for details.

| Feature | Status |
| --- | :---: |
| WebSocket and Webhook connections with shared event routing and lifecycle management | ✅ |
| Receive and send direct, group, and channel messages | ✅ |
| Reply to messages, including private replies to group messages | ✅ |
| Recall and reference messages; stream replies and offer suggested responses in direct messages | ✅ |
| Build rich-media messages; upload media from URLs or local files, including chunked uploads and Markdown assets | ✅ |
| Build buttons and handle interaction callbacks | ✅ |
| Query bot profiles, generate share links, and manage menus and command panels | ✅ |
| Manage group information, announcements, bot permissions, members, moderation, blacklists, join requests, and approval settings | ✅ |
| Manage channels, subchannels, members, roles, permissions, schedules, forums, and audio | ✅ |
| Cache Access Tokens, deduplicate concurrent refreshes, configure custom HTTP clients, enable GET retries, and inspect API errors | ✅ |

## Guides (in Chinese)

- [Receive messages and register handlers](wiki/getting-started/events/routing.md)
- [Send text, Markdown, and media messages](wiki/server-api/messages/README.md)
- [Add buttons and handle interaction callbacks](wiki/server-api/messages/interactions/README.md)
- [Manage groups](wiki/server-api/group-management/README.md)
- [Manage channels](wiki/server-api/channel-management/README.md)
- [Look up bot profiles, generate share links, and manage menus and command panels](wiki/server-api/robot/README.md)

## Contributing

We welcome AI-assisted contributions to both code and documentation. Before opening a pull request, review the full diff, check your code and comments against the [Go SDK development rules](.agents/rules/go-sdk.md), and run the relevant tests.

- **For Go changes**, run `go test ./...` and `go vet ./...` from the repository root. These commands run the test suite and check for common coding errors.
- **For changes to QQ API calls, event delivery, or messaging**, test the affected features with a real QQ bot. Include the test steps and results in your pull request.
- **To preview the documentation**, run `npm ci` from the repository root to install dependencies, then `npm run docs:dev` to start the local preview server.

[Contributing guide](CONTRIBUTING.md) · [Code of conduct](CODE_OF_CONDUCT.md) · [Report a vulnerability](SECURITY.md) · [Accessibility](ACCESSIBILITY.md)

GoQQBot is licensed under the [MIT License](LICENSE).
