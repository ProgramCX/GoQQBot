# 发送单聊消息

用 `*types.Context` 回复当前用户。在没有当前事件的后台任务中，用 `*api.Client` 指定目标。

## 回复与输入状态

将下面的处理函数注册到单聊命令。

```go
package guide

import (
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func ReplyPrivate(ctx *types.Context) error {
	if err := ctx.Reply(message.Typing(5)); err != nil {
		return err
	}
	return ctx.Reply(message.Markdown("## 查询完成\n这里放业务结果。"))
}
```

用 `ctx.ReplyText("查询完成")` 回复普通文字。构造消息不会联网，调用 `Reply` 才会发送。

## 为单聊消息添加自动建议

调用 `SuggestPrompt` 可以在单聊文本或 Markdown 消息下方列出建议。用户点击一条建议后，QQ 会以用户的身份发送该条文字。建议中如果包含命令，机器人可以用现有的命令处理函数接收。

```go
package guide

import (
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func ReplyWithSuggestions(ctx *types.Context) error {
	reply := message.Text("请选择要查看的内容。").
		SuggestPrompt("查看帮助", "查看菜单")
	return ctx.Reply(reply)
}
```

将 `message.Text` 换成 `message.Markdown` 即可为 Markdown 正文添加建议。再次调用 `SuggestPrompt` 会替换已有建议。

[QQ 单聊发送接口](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_messages.post.html)允许每条消息附带 1 至 3 条建议，每条最多 20 个汉字。SDK 按 Unicode 码点计数，空字符串和纯空白均无效。建议不符合要求、消息类型不支持或会话不是单聊时，`Build` 或发送方法会返回 `message.ErrInvalidMessage`，可用 `errors.Is` 判断。

流式消息需要在最后一个片段中添加建议，详见[单聊流式消息](../streaming.md)。

## 后台业务主动发送

下面的函数接收业务系统提供的客户端和已知的 `user_openid`。调用方传入可取消的上下文。

```go
package guide

import (
	"context"

	"github.com/ProgramCX/GoQQBot/pkg/api"
	"github.com/ProgramCX/GoQQBot/pkg/message"
)

func NotifyPrivate(ctx context.Context, client *api.Client, userOpenID string) (*message.ReplyResult, error) {
	return client.SendMessage(ctx, message.Target{
		Scene: message.SceneC2C,
		ID:    userOpenID,
	}, message.Text("你的任务已完成。"))
}
```

使用 `client.SendWakeup(ctx, userOpenID, outgoing)` 显式发送单聊唤醒消息。

## 序号与失败处理

用同一个 `Context` 回复多次时，SDK 会分配递增的 `msg_seq`。并发回复也会使用不同序号。需要自行控制重试时，可以通过 `.Sequence(n)` 指定序号。

`ctx.SendReply(ctx.RequestContext(), outgoing)` 返回发送结果。撤回这条消息时用 `ID`，在后续回复中引用它时用 `ExtInfo.RefIndex`。详见[引用与撤回](../reference-and-recall.md)。

## 注意事项

- `Typing(seconds)` 仅用于单聊。取值为 1 至 60 秒，依据 SDK 的参数校验。每次调用只发一次请求，不会在后台刷新。
- QQ 检查主动消息（proactive message）的权限和配额。唤醒消息同样受主动发送限制。
- 请求失败仍会消耗序号。SDK 不自动重试 POST。
- 如果同时调用使用固定序号的旧发送函数，可能打乱 SDK 分配的序号。
- 撤回时请传入消息 ID，SDK 无法通过引用索引找到要撤回的消息。

## 另请参阅

[文本消息](../types/text.md) · [Markdown](../types/markdown.md) · [引用与撤回](../reference-and-recall.md) · [官方发送单聊消息](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_messages.post.html)
