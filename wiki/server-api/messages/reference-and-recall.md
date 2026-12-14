# 引用与撤回消息

机器人收到一条消息后，直接调用 `ctx.Reply` 就能回复。如果想让 QQ 在回复中显示原消息，把原消息的索引传给 `Reference`。如果还需要撤回这条回复，用 `ctx.SendReply` 发送并保存返回的 `result.ID`。

## 引用收到的消息

以下代码用 `MessageIndex()` 读取当前消息的索引。QQ 没有提供索引时，机器人照常回复，只是不会附上原消息。即使 `MessageScene` 为 `nil`，也可以直接调用 `MessageIndex()`，此时返回空字符串。

```go
package guide

import (
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func ReplyWithReference(ctx *types.Context) error {
	m, err := ctx.Message()
	if err != nil {
		return err
	}
	reply := message.Text("已收到这条消息。")
	if index := m.MessageScene.MessageIndex(); index != "" {
		reply = reply.Reference(index)
	}
	return ctx.Reply(reply)
}
```

`Reference` 只决定回复中显示哪条消息。`Context` 仍会用收到的消息 ID（`m.ID`）填写被动回复所需的 `msg_id`。

## 选择对应的消息 ID 或索引

如果 A 引用了 B 的消息并向机器人提问，要在回复中引用 A 的问题，使用 `msg_idx`。要查看 A 引用的是 B 的哪条消息，读取 `ref_msg_idx`。

| 标识 | 来源 | 用途 |
| --- | --- | --- |
| 收到的消息 ID `d.id` | `m.ID` | 被动回复时，`Context` 会自动将这条消息的 ID 填入 `msg_id` |
| 当前消息的索引 `msg_idx` | `m.MessageScene.MessageIndex()` | 在回复中引用当前消息 |
| 被引用消息的索引 `ref_msg_idx` | `m.MessageScene.ReferencedIndex()` | 通过 QQ 返回的索引查看当前消息引用了哪条消息 |
| 机器人发送结果中的 `id` | `result.ID` | 撤回机器人刚发出的消息 |
| 机器人消息的引用索引 `ref_idx` | `result.ExtInfo.RefIndex` | 在之后的消息中引用机器人的这条回复 |
| 交互事件最外层的 `id` | `ctx.Payload.ID` | 回复交互事件时，将这个 ID 填入 `event_id`。发送[交互确认（ACK）](interactions/button-callbacks.md)时用的是内层的 `d.id` |

一条消息经过多次引用后，QQ 返回的 `msg_idx` 和 `ref_msg_idx` 可能对不上，也可能只提供以 `TMP_` 开头的临时索引或折叠后的文字摘要。SDK 会原样保留这些数据。仅凭索引可能无法还原完整的引用关系。跨平台转发消息或建立历史消息索引时，请自行记录消息 ID 和对应关系。

## 撤回机器人的回复

以下代码先发送一条消息，再立即用 `result.ID` 将它撤回。如果需要稍后撤回，先保存这个 ID。

```go
package guide

import (
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func SendAndRecall(ctx *types.Context) error {
	result, err := ctx.SendReply(ctx.RequestContext(), message.Text("这是一条撤回演示消息。"))
	if err != nil {
		return err
	}
	return ctx.Recall(result.ID)
}
```

`ctx.Recall` 会撤回当前会话中指定的消息。请传入要撤回的消息 ID，引用索引（`REFIDX`）不能用于撤回。

在后台任务中，可以用 `Client.RecallMessage(ctx, target, messageID)` 指定单聊或群聊。要在频道中撤回消息并隐藏撤回提示，请使用[频道消息接口](channel/messages.md)。

## 撤回权限和时限

- 单聊中，机器人只能撤回自己发送的消息。
- 群聊中，机器人需要管理员权限才能撤回其他成员的消息。QQ 会检查是否超过两分钟的撤回时限，以及机器人是否有权撤回这条消息。
- `Context.Recall` 支持子频道和频道私信。在频道私信中，机器人只能撤回自己的消息。

## 处理撤回错误

如果 QQ 提示消息查询失败或撤回失败，先确认消息是否还在，再决定是否重试。SDK 不会自动重试撤回操作。

用 `errors.Is` 判断错误属于下表中的哪一类。要查看 QQ 返回的原始错误码、HTTP 状态码和 `TraceID`，用 `errors.As` 取出 `*api.APIError`。通用错误和 SDK 无法识别的错误码也会保留在其中。

| 平台错误码 | SDK 错误 | 含义 |
| --- | --- | --- |
| `40012010` | `api.ErrAPIAccessDenied` | 应用无权调用此接口 |
| `40062003`、`306004` | `api.ErrOperationDenied` | 机器人无权执行此操作 |
| `40064004` | `api.ErrRecallWindowExpired` | 这条消息已超过允许撤回的时限 |
| `40064009` | `api.ErrRecalledByOtherMember` | 其他群成员已撤回这条消息 |
| `40064010` | `api.ErrAlreadyRecalled` | 当前机器人已撤回这条群消息 |
| `40061001`、`306001` | `api.ErrInvalidAPIParameters` | 请求参数无效 |
| `40061002`、`306002` | `api.ErrInvalidMessageID` | 消息 ID 无效 |
| `306003` | `api.ErrRecallMessageLookup` | QQ 未能获取这条消息 |
| `306006` | `api.ErrRecallChannelLookup` | QQ 未能获取该子频道的信息 |
| `50065001`、`306005` | `api.ErrRecallFailed` | QQ 返回错误，提示撤回消息失败 |

## 另请参阅

[读取富文本](rich-content.md) · [官方单聊撤回](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_messages_message_id.delete.html) · [官方群聊撤回](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages_message_id.delete.html) · [官方群聊引用字段](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages.post.html)
