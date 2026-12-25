# GoQQBot

[English](README.md) · [简体中文](README_CN.md)

![Go 1.24.4+](https://img.shields.io/badge/Go-1.24.4%2B-00ADD8?logo=go) [![MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

GoQQBot 是一款基于 QQ 机器人 API v2 的 Go 语言开发工具包（SDK）。机器人可以通过 WebSocket 或 Webhook 接收事件，并使用同一套接口回复单聊、群聊和频道消息。

后台服务也可以直接调用 SDK 提供的群聊、频道和机器人管理接口，无需建立事件连接。

[在线文档](https://programcx.github.io/GoQQBot/) · [快速开始](wiki/getting-started/quick-start.md) · [接口覆盖范围](wiki/reference/coverage.md)

## 安装

GoQQBot 要求 Go 1.24.4 或更高版本。请在 Go 项目的根目录下运行以下命令，将 GoQQBot 添加为项目依赖。

```sh
go get github.com/ProgramCX/GoQQBot
```

## 快速开始

下面的程序通过 WebSocket 接收单聊和群聊消息，并在收到 `/hello` 命令后向用户问好。

### 配置机器人

请登录 [QQ 机器人运营与管理后台](https://q.qq.com/qqbot/dashboard/)，将接入方式设为 WebSocket。随后，在项目根目录下创建 `config.yaml`，将配置中的 `your-app-id` 和 `your-app-secret` 分别替换为机器人的 AppID 和 AppSecret。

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

配置中的 `GROUP_AND_C2C_EVENT` 用于订阅单聊消息和群成员 @机器人的消息。其他事件所需的订阅项见[事件订阅对照表](wiki/getting-started/events/intents.md)。

如果希望通过公网 HTTPS 接收事件回调，请参阅 [Webhook 配置指南](wiki/getting-started/events/webhook.md)。

### 编写程序

将以下代码保存为项目根目录下的 `main.go`。程序为单聊和群聊中的 `/hello` 命令注册了同一个处理函数 `hello`。调用 `ctx.ReplyText` 时，SDK 会根据收到的消息自动确定回复对象。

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
			return ctx.ReplyText("用法：/hello 名字")
		}
		return ctx.ReplyText("你好，" + ctx.Args[0])
	}
	bot.OnCommand("hello", message.C2C_MESSAGE_CREATE, hello)
	bot.OnCommand("hello", message.GROUP_AT_MESSAGE_CREATE, hello)

	if err := bot.StartWithGracefulShutdown(); err != nil {
		log.Fatal(err)
	}
}
```

### 启动机器人并验证回复

在项目根目录下运行以下命令。

```sh
go run .
```

机器人启动后，打开 QQ，在与机器人的单聊窗口中发送 `/hello A`。在测试群中使用同一命令时，请先 @机器人。两种情况下，机器人都会在当前会话中回复「你好，A」。如果省略名字，机器人会提示「用法：/hello 名字」。

## 已实现功能

> [!NOTE]
> **QQ API 支持范围：** SDK 已按 QQ 官方变更记录中标注为 2026 年 12 月 18 日的条目更新。[实机测试](examples/suggestions/README.md)确认，单聊 Markdown 自动建议、两种流式回复和机器人入群事件回复均正常。机器人回复群消息接收范围变更事件时，QQ 返回 `40034027`。详情见 [QQ 机器人 API v2 官方变更记录](https://bot.q.qq.com/wiki/develop/api-v2/changelog.html)和[接口覆盖表](wiki/reference/coverage.md)。

| 功能 | 状态 |
| --- | :---: |
| WebSocket 和 Webhook 接入，共用事件路由与生命周期管理 | ✅ |
| 接收和发送单聊、群聊及频道消息 | ✅ |
| 回复消息，包括通过群消息私聊发送者 | ✅ |
| 撤回和引用消息；在单聊中发送流式回复和自动建议 | ✅ |
| 构造富媒体消息；通过 URL 或本地文件上传素材，包括分片上传和 Markdown 素材上传 | ✅ |
| 构造按钮并处理交互回调 | ✅ |
| 查询机器人资料、生成分享链接、管理菜单和指令面板 | ✅ |
| 管理群资料、公告、机器人权限、成员、禁言、黑名单、入群申请和审批策略 | ✅ |
| 管理频道、子频道、成员、身份组、权限、日程、论坛和音频 | ✅ |
| 缓存 Access Token、合并并发刷新请求、配置自定义 HTTP 客户端、启用 GET 重试并读取 API 错误信息 | ✅ |

## 功能指南

- [接收消息与注册处理函数](wiki/getting-started/events/routing.md)
- [发送文本、Markdown 和富媒体消息](wiki/server-api/messages/README.md)
- [添加按钮与处理交互回调](wiki/server-api/messages/interactions/README.md)
- [管理群聊](wiki/server-api/group-management/README.md)
- [管理频道](wiki/server-api/channel-management/README.md)
- [查询机器人资料、生成分享链接和管理菜单与指令面板](wiki/server-api/robot/README.md)

## 参与开发

GoQQBot 欢迎开发者使用 AI 辅助编写代码和文档。提交前，贡献者需要逐项审查改动，确认代码和注释符合[项目规范](.agents/rules/go-sdk.md)，并完成相关测试。

- **修改 Go 代码后**，请在仓库根目录下运行 `go test ./...` 执行测试，并运行 `go vet ./...` 进行静态检查。
- **改动涉及 QQ 接口调用、事件接收或消息收发时**，请使用真实的 QQ 机器人进行实机测试，并在拉取请求（PR）中说明测试过程和结果。
- **预览文档时**，请在仓库根目录下运行 `npm ci` 安装依赖，再运行 `npm run docs:dev` 启动本地预览服务。

[贡献指南](CONTRIBUTING.md) · [社区行为准则](CODE_OF_CONDUCT.md) · [报告安全漏洞](SECURITY.md) · [无障碍说明](ACCESSIBILITY.md)

GoQQBot 采用 [MIT 许可证](LICENSE)。
