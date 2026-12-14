# 接收群聊消息

注册 `OnMessage(eventType, handler)` 处理群消息的正文和附件。

## 配置事件订阅

### 使用 WebSocket

将需要的订阅项添加到 `config.yaml` 现有的 `connection.websocket.intents` 列表中，保留已有的其他订阅。保存配置后重启机器人。

```yaml
connection:
  mode: websocket
  websocket:
    intents:
      - GROUP_AND_C2C_EVENT
```

[各 Intent 对应的事件](../../../getting-started/events/intents.md)

### 使用 Webhook

打开 QQ 机器人运营与管理后台的 **开发设置 → 事件订阅与回调**，将接入方式设为 **Webhook**。在 **接收事件配置** 中选择 **部分接收**，按事件标识勾选 「群事件」里的 **群消息事件 AT 事件**（`GROUP_AT_MESSAGE_CREATE`）。应用已获准接收群全量消息时，可另勾选 **群消息事件创建**（`GROUP_MESSAGE_CREATE`），然后保存设置。如果已选择 **全部接收**，可以跳过逐项勾选这一步。

[QQ 机器人运营与管理后台](https://q.qq.com/qqbot/dashboard/) · [配置 HTTPS 回调](../../../getting-started/events/webhook.md)

## 将消息交给业务服务

在机器人启动前调用下面的注册函数。业务服务接收解析后的消息副本，可以从中读取发送者、卡片和引用条目。

```go
package guide

import (
	"context"

	"github.com/ProgramCX/GoQQBot/pkg/goqqrobot"
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func RegisterGroupReceiver(bot *goqqrobot.Bot, consume func(context.Context, *message.Received) error) {
	handler := func(ctx *types.Context) error {
		m, err := ctx.Message()
		if err != nil {
			return err
		}
		return consume(ctx.RequestContext(), m)
	}
	bot.OnMessage(message.GROUP_AT_MESSAGE_CREATE, handler)
	bot.OnMessage(message.GROUP_MESSAGE_CREATE, handler)
}
```

## 常用字段

使用 `ctx.Message()` 返回的消息读取以下字段。卡片和嵌套结构见[读取富文本](../rich-content.md)。

| 读取内容 | 字段或方法 |
| --- | --- |
| 群会话 | `m.GroupOpenID` / `m.ConversationID()` |
| 跨应用群标识 | `m.UnionGroupOpenID`，仅在绑定第三方应用且 QQ 下发时有值 |
| 消息发送者 | `m.Author.MemberOpenID` / `m.SenderID()` |
| 群内昵称、头像 | `m.Author.MemberNickname`、`m.Author.Avatar` |
| 原始正文 | `m.Content` |
| 消息类型 | `m.MessageType` |
| 消息中 @的成员 | `m.Mentions` |
| 当前消息及嵌套消息中的图片 | `m.Images()` |
| 消息的引用关系及相关索引 | `m.MessageScene`、`m.MsgElements` |

## 分别订阅事件和注册处理函数

为群聊中 @机器人的消息和单聊消息订阅 `GROUP_AND_C2C_EVENT`。配置方式见[事件订阅](../../../getting-started/events/README.md)。

## 注意事项

- 命令优先处理。未知命令和只有附件的消息仍可进入 `OnMessage`。
- 要接收群内的全部消息，除了注册处理函数，还要在 QQ 平台开通权限并订阅相应事件。
- 群消息与群成员管理事件各用不同订阅。
- `GROUP_MEMBER_EVENT` 用于订阅成员增减与入群申请。用 `OnEvent` 注册后，通过 `ctx.GroupMemberChange()` 或 `ctx.GroupJoinRequest()` 读取数据。
- 处理函数可并发运行。同一群需要逐条处理时，由业务服务协调。
- WebSocket 重放事件时，应用可能多次收到同一事件。请确保重复处理时不会重复写入数据。

## 另请参阅

[发送群聊消息](send.md) · [读取富文本](../rich-content.md) · [官方群 @事件](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_at_message_create.html) · [官方群全量事件](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_message_create.html)
