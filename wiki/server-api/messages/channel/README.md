# 收发频道消息

子频道消息和频道私信可以共用 `ctx.Reply`。

## 配置事件订阅

### 使用 WebSocket

将需要的订阅项添加到 `config.yaml` 现有的 `connection.websocket.intents` 列表中，保留已有的其他订阅。保存配置后重启机器人。

```yaml
connection:
  mode: websocket
  websocket:
    intents:
      - PUBLIC_GUILD_MESSAGES
      - DIRECT_MESSAGE
```

[各 Intent 对应的事件](../../../getting-started/events/intents.md)

### 使用 Webhook

打开 QQ 机器人运营与管理后台的 **开发设置 → 事件订阅与回调**，将接入方式设为 **Webhook**。在 **接收事件配置** 中选择 **部分接收**，根据需要勾选 `AT_MESSAGE_CREATE`（子频道 @机器人）和 `DIRECT_MESSAGE_CREATE`（频道私信），然后保存设置。如果已选择 **全部接收**，可以跳过逐项勾选这一步。

[QQ 机器人运营与管理后台](https://q.qq.com/qqbot/dashboard/) · [配置 HTTPS 回调](../../../getting-started/events/webhook.md)

## 接收并回复频道 @消息

启动机器人前，请注册以下处理函数。通过 WebSocket 订阅频道 @消息时选择 `PUBLIC_GUILD_MESSAGES`。频道私信选择 `DIRECT_MESSAGE`。

```go
package guide

import (
	"github.com/ProgramCX/GoQQBot/pkg/goqqrobot"
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func RegisterChannel(bot *goqqrobot.Bot) {
	bot.OnMessage(message.AT_MESSAGE_CREATE, func(ctx *types.Context) error {
		return ctx.ReplyText("已收到频道消息。")
	})
	bot.OnMessage(message.DIRECT_MESSAGE_CREATE, func(ctx *types.Context) error {
		return ctx.ReplyText("已收到频道私信。")
	})
}
```

## ID 的区别

`ctx.Reply` 会根据当前事件确定回复对象。下表列出了不同会话使用的标识。

| 会话类型 | `message.Scene` | 发送时使用的标识 |
| --- | --- | --- |
| 子频道消息 | `SceneChannel` | `channel_id` |
| 频道私信 | `SceneDirectMessage` | 私信会话的 `guild_id` |
| QQ 单聊 | `SceneC2C` | `user_openid` |

## 当前覆盖范围

`ctx.ChannelMessage()` 可读取频道专用字段，包括成员、消息序号和引用。审核及表态事件通过 `OnEvent` 注册，分别用 `ctx.ChannelMessageAudit()` 和 `ctx.ChannelReaction()` 解析。表态事件可用 `ctx.Reply` 回复当前子频道，SDK 使用外层事件 ID 作为回复来源。

## 注意事项

- 请按 QQ 已授予的权限订阅事件。仅将订阅改为 `MESSAGE_CREATE` 无法取得接收全量消息的权限。
- 频道消息和私信与 QQ 群聊、单聊使用不同 ID 和权限。频道本身的 ID 无法替代频道私信会话的 `guild_id`。
- 发送频道私信前，可用 `CreateDirectSession` 与同一频道内的成员建立会话。频道资料、权限和内容操作见[频道管理](../../channel-management/README.md)。

## 另请参阅

[频道发送与撤回](messages.md) · [频道表情表态](reactions.md) · [官方发送子频道消息](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/send.html) · [官方频道私信](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/channel/message/dms.html)
