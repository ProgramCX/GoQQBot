# 发送及撤回频道消息

发送普通文本和 Markdown 时优先用 `ctx.Reply`。发送嵌入消息（Embed）、图片 URL 或本地图片时，使用 `channel.NewClient(client)` 创建频道客户端。

## 配置事件订阅

下列订阅用于接收审核结果。应用可以直接调用发送和撤回接口。

### 使用 WebSocket

将需要的订阅项添加到 `config.yaml` 现有的 `connection.websocket.intents` 列表中，保留已有的其他订阅。保存配置后重启机器人。

```yaml
connection:
  mode: websocket
  websocket:
    intents:
      - MESSAGE_AUDIT
```

[各 Intent 对应的事件](../../../getting-started/events/intents.md)

### 使用 Webhook

打开 QQ 机器人运营与管理后台的 **开发设置 → 事件订阅与回调**，将接入方式设为 **Webhook**。在 **接收事件配置** 中选择 **部分接收**，按事件标识勾选 `MESSAGE_AUDIT_PASS` 和 `MESSAGE_AUDIT_REJECT`，然后保存设置。如果已选择 **全部接收**，可以跳过逐项勾选这一步。

[QQ 机器人运营与管理后台](https://q.qq.com/qqbot/dashboard/) · [配置 HTTPS 回调](../../../getting-started/events/webhook.md)

## 使用统一接口回复消息

将下面的函数注册到频道消息事件。

```go
package guide

import (
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func ReplyChannelMarkdown(ctx *types.Context) error {
	return ctx.Reply(message.Markdown("## 今日公告\n服务运行正常。"))
}
```

统一发送接口返回 `message.ReplyResult`。`Timestamp` 的类型是 `time.Time`。

## 通过旧版频道接口发送消息

下面的代码用旧版接口演示如何构造 Embed 消息。新代码可调用 `SendChannelMessage(ctx, channelID, body, image)`，最后一个参数为 `nil` 时发送 JSON。发送本地图片时，传入 `&channel.LocalImage{Filename: "image.png", Data: data}`。

```go
package guide

import (
	channelAPI "github.com/ProgramCX/GoQQBot/pkg/api/channel"
	"github.com/ProgramCX/GoQQBot/pkg/message"
	channelMessage "github.com/ProgramCX/GoQQBot/pkg/message/channel"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func SendChannelEmbed(ctx *types.Context, channelID, sourceID string) (*message.SendMessageResponse, error) {
	return channelAPI.SendEmbed(ctx, channelID, &channelMessage.MessageEmbed{
		Title:  "服务状态",
		Prompt: "服务状态更新",
		Fields: []channelMessage.MessageEmbedField{{Name: "运行正常"}},
	}, sourceID)
}
```

## 撤回指定的频道消息

`ctx.Recall(messageID)` 撤回当前会话中的指定消息。需要隐藏撤回提示时，使用频道客户端的 `RecallChannelMessage` 或 `RecallDirectMessage`，并传入 `RecallOptions{HideTip: true}`。下面的代码使用兼容旧版的接口。

```go
package guide

import (
	channelAPI "github.com/ProgramCX/GoQQBot/pkg/api/channel"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func RecallChannel(ctx *types.Context, channelID, messageID string) error {
	return channelAPI.RecallChannelMessage(ctx, channelID, messageID, false)
}

func RecallChannelDM(ctx *types.Context, dmGuildID, messageID string) error {
	return channelAPI.RecallDM(ctx, dmGuildID, messageID, false)
}
```

最后的布尔参数是 `hideTip`，用于请求隐藏撤回提示。

## 创建并发送频道私信

用 `CreateDirectSession(ctx, guildID, recipientID)` 创建会话，再把返回的 `GuildID` 传给 `SendDirectMessage`。`recipientID` 是同一频道内的成员 ID。

```go
package guide

import (
	"context"

	"github.com/ProgramCX/GoQQBot/pkg/api/channel"
	"github.com/ProgramCX/GoQQBot/pkg/message"
	channelmsg "github.com/ProgramCX/GoQQBot/pkg/message/channel"
)

func SendDirect(ctx context.Context, client *channel.Client, guildID, memberID string) (*message.ReplyResult, error) {
	session, err := client.CreateDirectSession(ctx, guildID, memberID)
	if err != nil {
		return nil, err
	}
	return client.SendDirectMessage(ctx, session.GuildID, channelmsg.ChannelSendMessage{
		Content: "你好，这是一条频道私信。",
	}, nil)
}
```

## 注意事项

在 QQ 客户端测试时，机器人成功通过频道私信发送了本地图片。

::: warning 频道私信撤回需要私域权限
测试频道私信撤回时，QQ 返回 `40012010`（应用无接口访问权限）。QQ 仅向私域机器人开放此接口。权限开通后，请将机器人从频道移除，再重新添加。
:::

- 需要读取发送响应中的作者、附件和频道字段时，调用 `channel.DecodeSentMessage(result)`。如果解析失败，先确认消息是否已发出，再决定是否重试。

- 返回平台错误码 `304023` 或 `304024` 时，可以通过 `errors.As` 读取 `*api.APIError` 的 `MessageAuditID`。订阅 `MESSAGE_AUDIT` 后，使用审核事件核对结果。

- 在频道中发送 Markdown 需要 QQ 开通相应权限。
- 如果统一发送接口已发出消息，但未能解析 QQ 的响应，调用会同时返回结果和错误。响应原文保存在结果的 `Raw` 中。
- 为兼容旧版，原接口保留 `message.SendMessageResponse.Timestamp` 的 `int64` 类型，并将 QQ 返回的 RFC3339 时间转换为 Unix 秒。
- 旧方法解析响应失败时，返回结果中没有 `Raw` 可供核对。消息可能已经发出，直接重发可能导致重复发送。
- 隐藏撤回提示的权限由平台检查。子频道、频道私信和 QQ 群聊、单聊均可使用[统一的消息撤回接口](../reference-and-recall.md)。

## 另请参阅

[频道概述](README.md) · [频道表态](reactions.md) · [官方频道发送](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/send.html) · [官方频道撤回](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/recall.html) · [官方频道私信](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/dms.html)
