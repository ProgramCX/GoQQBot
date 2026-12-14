# 处理按钮回调

用户点击回调按钮后，SDK 会根据按钮 ID 查找处理函数。先用 `button.Callback(...).ID("refresh")` 设置按钮 ID，再用 `OnButton("refresh", ...)` 注册处理函数。请在 `bot.Run` 之前完成注册。在处理函数中调用 `ctx.Interaction()` 即可读取按钮携带的数据。

```go
package guide

import (
	"context"
	"time"

	"github.com/ProgramCX/GoQQBot/pkg/goqqrobot"
	"github.com/ProgramCX/GoQQBot/pkg/message/interaction"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func registerRefresh(bot *goqqrobot.Bot, refresh func(context.Context, string) error) {
	bot.OnButton("refresh", func(ctx *types.Context) error {
		event, err := ctx.Interaction()
		if err != nil {
			return err
		}
		ackCtx, cancel := context.WithTimeout(ctx.RequestContext(), 2*time.Second)
		err = ctx.AckInteractionContext(ackCtx, interaction.InteractionCallbackCodeSuccess)
		cancel()
		if err != nil {
			return err
		}
		if err := refresh(ctx.RequestContext(), event.Data.Resolved.ButtonData); err != nil {
			return err
		}
		return ctx.ReplyText("刷新完成")
	})
}
```

## 配置事件订阅

### 使用 WebSocket

将需要的订阅项添加到 `config.yaml` 现有的 `connection.websocket.intents` 列表中，保留已有的其他订阅。保存配置后重启机器人。

```yaml
connection:
  mode: websocket
  websocket:
    intents:
      - INTERACTION
```

[各 Intent 对应的事件](../../../getting-started/events/intents.md)

### 使用 Webhook

打开 QQ 机器人运营与管理后台的 **开发设置 → 事件订阅与回调**，将接入方式设为 **Webhook**。在 **接收事件配置** 中选择 **部分接收**，按事件标识勾选 `INTERACTION_CREATE`（互动事件），然后保存设置。如果已选择 **全部接收**，可以跳过逐项勾选这一步。

[QQ 机器人运营与管理后台](https://q.qq.com/qqbot/dashboard/) · [配置 HTTPS 回调](../../../getting-started/events/webhook.md)

## 路由与读取字段

SDK 按以下优先级选择一个处理函数。

- `OnButton` 或 `OnMenu`。
- `OnInteraction(kind, handler)`。
- `OnEvent(message.INTERACTION_CREATE, handler)`。

没有按钮 ID 时，可按交互类型解析 `ButtonData`。

| 字段或方法 | 含义 |
| --- | --- |
| `event.ID` | 交互事件正文中的 `d.id`，用于 ACK |
| `ctx.Payload.ID` | 外层事件 ID，用于以被动消息（passive message）回复此次交互 |
| `event.Kind()` | 优先使用外层 `type`，如果没有该字段，则使用 `data.type` |
| `event.Data.Resolved.ButtonID` | 按钮标识 |
| `event.Data.Resolved.ButtonData` | 按钮携带的业务数据 |
| `event.Scene`、会话和用户字段 | 会话类型和操作者信息，具体字段取决于 QQ 返回的数据 |
| `event.Raw` | 原始事件数据的副本 |

`ctx.Interaction()` 直接读取本地收到的事件。即使没有配置 API 客户端，也可以用这个方法。SDK 不认识的字段仍会留在原始数据里。

## 交互类型

根据平台事件类型选择 SDK 常量和读取字段。

| 值 | SDK 常量 | 读取交互数据的字段 |
| --- | --- | --- |
| 11 | `InteractionTypeButton` | `Resolved.ButtonID`、`ButtonData` |
| 12 | `InteractionTypeMenu` | `Resolved.FeatureID` |
| 13 | `InteractionTypeFeedback` | `Resolved.FeedbackOpt`、`Checked` 等实际字段 |
| 14 | `InteractionTypeClearSession` | `Resolved.MessageScene` 等实际字段 |
| 15 | `InteractionTypeStory` | `Resolved.Action`、`MessageScene` |
| 16 | `InteractionTypeSwitchModel` | `Resolved.MessageScene` 等实际字段 |
| 18 | `InteractionTypeUserAuthorize` | `Resolved.AuthorizeData` |
| 19 | `InteractionTypeGroupAuthorize` | `Resolved.AuthorizeData` |
| 20 | `InteractionTypeGroupAuthorizeStatus` | `Resolved.AuthorizeData` |

对于未知的交互类型，可以直接用类型编号注册 `OnInteraction`，也可以交给默认事件处理函数。

## 正确 ACK

用 `event.NeedsAcknowledgement()` 判断是否需要 ACK。平台要求类型 11 和 12 回复 ACK。其他类型可按需确认。

| 响应码 | SDK 常量 |
| --- | --- |
| 0 成功 | `InteractionCallbackCodeSuccess` |
| 1 失败 | `InteractionCallbackCodeFailed` |
| 2 操作过于频繁 | `InteractionCallbackCodeFrequent` |
| 3 重复操作 | `InteractionCallbackCodeDuplicate` |
| 4 无权限 | `InteractionCallbackCodeNoPermission` |
| 5 仅管理员可操作 | `InteractionCallbackCodeAdminOnly` |

ACK 请求为 `PUT /interactions/{d.id}`。`ctx.Reply` 使用外层事件 ID 作为 `event_id`，见 [API 调用](../../../getting-started/api-calls.md)。

## 注意事项

- 示例假定刷新操作不需要额外授权。实际使用时，请在发送成功 ACK 前快速检查用户权限。
- 发出成功 ACK 后，后台操作仍可能失败。如果回调把操作交给后台协程，应用要负责管理这些协程。
- `event.Raw` 可能包含敏感信息。整体写入日志会暴露这些字段。
- `AuthorizeData` 是可选字段，读取前请检查指针是否为 nil。
- 对类型 14 的交互返回成功码后，QQ 客户端可能会提示清空会话。
- 发送消息无法代替 ACK。外层事件 ID 不适用于 ACK。
- QQ 要求指令回调在三秒内得到响应，排队和网络传输都计入这三秒。SDK 不会自动发送 ACK 或重试。
- 同一 `Context` 仅允许一次 ACK 尝试。并发调用及失败请求也计入次数。第二次返回 `types.ErrInteractionResponseAttempted`。调用前已取消的上下文不消耗次数。
- 首次请求可能已经到达 QQ。确认需要重试后，请在应用中调用 `ctx.Client.AcknowledgeInteraction(op, event.ID, code)`。
- 同一次互动重复送达时，每次投递都会创建新的 `Context`，ACK 次数也分别计算。业务可以根据互动 ID 或业务键识别重复请求，避免重复执行操作。

## 另请参阅

[发送回调按钮](buttons.md) · [快捷菜单](menus-and-panels.md) · [QQ 官方：互动事件](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/interaction_create.html) · [QQ 官方：互动事件响应](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/interactions_interaction_id.put.html)
