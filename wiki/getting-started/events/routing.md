# 注册命令与普通消息处理函数

群聊和单聊可以共用同一个处理函数。SDK 会根据上下文确定回复对象，你无需手动拼接群聊或单聊的请求路径。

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

[各 Intent 对应的事件](./intents.md)

### 使用 Webhook

打开 QQ 机器人运营与管理后台的 **开发设置 → 事件订阅与回调**，将接入方式设为 **Webhook**。在 **接收事件配置** 中选择 **部分接收**，按事件标识勾选 `C2C_MESSAGE_CREATE` 和 `GROUP_AT_MESSAGE_CREATE`。其他处理函数按实际事件勾选，然后保存设置。如果已选择 **全部接收**，可以跳过逐项勾选这一步。

[QQ 机器人运营与管理后台](https://q.qq.com/qqbot/dashboard/) · [配置 HTTPS 回调](./webhook.md)

## 按类型注册

在 Bot 启动前调用下面的注册函数。

```go
package guide

import (
	"github.com/ProgramCX/GoQQBot/pkg/goqqrobot"
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func Register(bot *goqqrobot.Bot) {
	hello := func(ctx *types.Context) error {
		name := "朋友"
		if len(ctx.Args) > 0 {
			name = ctx.Args[0]
		}
		return ctx.ReplyText("你好，" + name)
	}
	bot.OnCommand("hello", message.C2C_MESSAGE_CREATE, hello)
	bot.OnCommand("hello", message.GROUP_AT_MESSAGE_CREATE, hello)
	bot.OnMessage(message.C2C_MESSAGE_CREATE, receive)
	bot.OnMessage(message.GROUP_AT_MESSAGE_CREATE, receive)
}

func receive(ctx *types.Context) error {
	msg, err := ctx.Message()
	if err != nil {
		return err
	}
	if len(msg.Images()) > 0 {
		return ctx.ReplyText("收到图片附件")
	}
	if ctx.Text() == "" {
		return nil
	}
	return ctx.ReplyText("收到：" + ctx.Text())
}
```

- `OnCommand` 先传命令，再传事件类型。
- `OnMessage` 先传事件类型，再传处理函数。
- `ctx.Text()` 去掉首尾空白。`ctx.Message().Content` 保留原始正文。

## 路由优先级

收到消息后，SDK 按以下顺序查找处理函数，只调用第一个匹配的函数。

1. 当前事件类型匹配的已注册命令。
2. 当前类型的 `OnMessage`。
3. `OnAnyMessage`，仅限已知消息类型。
4. 为兼容旧版而保留的处理方式，包括旧构造器的默认处理函数。

命令 -> 当前类型的 OnMessage -> OnAnyMessage -> 兼容路径

未知命令和仅含附件的消息可进入 `OnMessage` 或 `OnAnyMessage`。

## 原始事件与交互

用 `OnEvent` 注册生命周期事件，再从 `ctx.Payload.D` 读取数据。解析时使用该事件对应的官方结构。

交互使用独立路由，依次匹配以下处理函数。

1. 按钮的 `OnButton` 或菜单的 `OnMenu`。
2. 按类型注册的 `OnInteraction`。
3. `OnEvent(INTERACTION_CREATE, ...)`。

## 注意事项

- 访问 `ctx.Args` 的下标前，先检查长度。
- 在同一位置重复注册时，最后注册的处理函数生效。SDK 会忽略值为 nil 的处理函数。
- 群聊中 @机器人的消息对应 `GROUP_AT_MESSAGE_CREATE`。开通后实际收到的群全量消息对应 `GROUP_MESSAGE_CREATE`。
- 注册群全量消息时，不会同时注册艾特事件。[事件订阅](README.md)需与平台权限匹配。
- 消息型 `OnEvent` 保留旧版兼容行为。统一接收正文和附件时，使用 `OnMessage`。
- 交互不会进入 `OnAnyMessage`。SDK 不自动 ACK，确认方式见[按钮回调](../../server-api/messages/interactions/button-callbacks.md)。
- 多个处理函数可能同时运行，每个函数都应响应 `ctx.RequestContext()`。
- 通过原指针使用 `Context`，避免复制整个结构。事件数据和 `Context` 的公开字段只供读取。

## 另请参阅

[消息富文本接收](../../server-api/messages/rich-content.md) · [按钮回调](../../server-api/messages/interactions/button-callbacks.md) · [官方事件结构](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/interface-framework/event-emit.html) · [官方群聊中 @机器人的消息消息事件](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_at_message_create.html)
