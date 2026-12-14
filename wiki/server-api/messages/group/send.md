# 发送群聊消息

单聊和群聊可以共用消息构造器和处理函数。回复群消息时，SDK 会根据事件确定群聊，并自动填写被动回复所需的消息 ID。

## 回复一个菜单

把以下函数注册到群聊命令。单聊命令也可复用该函数。

```go
package guide

import (
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/pkg/message/button"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func ReplyGroupMenu(ctx *types.Context) error {
	return ctx.Reply(message.Markdown("## 功能菜单\n请选择操作。").Buttons(
		button.Command("帮助", "/help").AutoSend(),
		button.Command("查询", "/query "),
	))
}
```

使用 `AutoSend()` 请求客户端在点击按钮后自动发送命令。按钮的详细用法见[发送按钮](../interactions/buttons.md)。

## 私聊回复群消息的发送者

在 `GROUP_AT_MESSAGE_CREATE` 或 `GROUP_MESSAGE_CREATE` 的处理函数中，用 `SendPrivateReply` 将当前群消息的 ID 作为被动回复来源。还需传入发送者的单聊 `user_openid`。应用可以在先前收到该用户的单聊事件时保存这个值。

```go
package guide

import (
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func ReplyPrivately(ctx *types.Context, userOpenID string) (*message.ReplyResult, error) {
	return ctx.SendPrivateReply(ctx.RequestContext(), userOpenID, message.Text("收到你的群消息了。"))
}
```

同一 `Context` 的群内和单聊回复共用递增的 `msg_seq`。从后台显式调用时，可通过 `Client.SendReply` 指定 `SceneC2C`、发送者的单聊 OpenID 和群消息 ID。

测试同一条群消息的回复配额时，保留原消息的 `msg_id`，在群内回复和私聊回复之间交替发送。每条新消息的回复额度都单独计算。群内测试菜单分别提供了测试回复次数和回复时限的消息。[运行群聊验收示例](../../../examples/README.md#在-qq-群运行验收菜单)

## 在后台向指定群聊发送消息

定时任务或业务服务可调用以下函数。

```go
package guide

import (
	"context"

	"github.com/ProgramCX/GoQQBot/pkg/api"
	"github.com/ProgramCX/GoQQBot/pkg/message"
)

func NotifyGroup(ctx context.Context, client *api.Client, groupOpenID string) (*message.ReplyResult, error) {
	return client.SendMessage(ctx, message.Target{
		Scene: message.SceneGroup,
		ID:    groupOpenID,
	}, message.Text("活动开始了。"))
}
```

要回复已有事件，使用 `Client.SendReply` 和 `message.ReplyTarget`。调用方保存回复来源并管理序号。

## 检查群聊是否支持按钮操作

同一个按钮用于单聊和群聊时，可用 `.Strict()` 检查当前场景是否支持所设的交互选项。

## 注意事项

- 在单聊中，SDK 会保留 `AutoSend()` 的自动发送设置。在群聊中，点击按钮后只会将命令填入输入框，通常需要用户手动发送。
- 使用 `.Strict()` 时，不支持的提示会返回本地错误。
- `groupOpenID` 取自当前机器人的有效群标识。
- QQ 会检查主动消息（proactive message）的发送权限和配额。被动回复时，请将 `msg_id` 设为原消息的 ID。
- 单聊输入状态和单聊流式消息不适用于群聊。
- QQ 要求私聊回复的接收者是该群消息的发送者，且与机器人为好友。传入群成员 `member_openid` 会导致目标校验失败。
- 对同一条群消息，群内回复和私聊回复共用 60 分钟的回复时限和次数上限。默认上限为 5 次。机器人开发者为该群群主或管理员时，上限是 50 次。[官方单聊发送接口](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_messages.post.html)
- QQ 返回 `40034128` 时，请根据原消息的发送时间和已成功回复的次数，判断是超过了时限还是用完了回复额度。QQ 也可能用 `304103` 或 `40034005` 表示消息 ID 已过期。通过 `errors.As` 读取 `*api.APIError` 可取得平台错误码。[官方群聊发送接口](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages.post.html)
- SDK 调整命令的填入或发送方式时，会保留按钮原有的频道身份组权限。

## 另请参阅

[Markdown](../types/markdown.md) · [引用与撤回](../reference-and-recall.md) · [官方群聊发送字段](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages.post.html)
