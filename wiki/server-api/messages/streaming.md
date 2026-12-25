# 流式发送单聊消息

在单聊中，可以一边生成内容，一边用流式消息更新同一条回复。每次调用发送方法时传入一个片段。

## 顺序发送两段内容

将下面的函数注册到单聊事件或命令。第一段从 `Index=0` 开始，后续片段携带上一次响应 ID。

```go
package guide

import (
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func ReplyStream(ctx *types.Context) error {
	first, err := ctx.SendStreamChunk(ctx.RequestContext(), message.StreamChunk{
		Index:       0,
		InputMode:   "append",
		InputState:  1,
		ContentType: "text",
		Content:     "第一段结果。",
	})
	if err != nil {
		return err
	}
	_, err = ctx.SendStreamChunk(ctx.RequestContext(), message.StreamChunk{
		Index:           1,
		InputMode:       "append",
		InputState:      10,
		ContentType:     "text",
		Content:         "第二段结果，生成结束。",
		StreamMessageID: first.ID,
	})
	return err
}
```

发送模型生成的内容时，先等待当前片段发送完成，再把返回的最新 ID 用于发送下一段。

## 在流式回复末尾添加自动建议

如果要在正文后显示建议，请跳过状态 `10`。建议已准备好时，直接从状态 `1` 进入 `20`。如果还需要时间生成建议，可先发送状态 `11` 的片段，最后用 `20` 完成回复。

请在状态 `1` 发完正文。QQ 实测中，状态 `11` 追加的正文没有显示。使用 `append` 模式在此片段填写“正在生成建议”后，再用状态 `20` 发送建议，客户端能显示完整正文和建议。详见[单聊实测记录](../../../examples/suggestions/README.md)。

下面的函数接收上一片段的响应 ID 和下一片段的序号。正文已经发送完毕，因此结束片段的 `Content` 留空。

```go
package guide

import (
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func FinishWithSuggestions(ctx *types.Context, previousID string, nextIndex int) error {
	_, err := ctx.SendStreamChunk(ctx.RequestContext(), message.StreamChunk{
		InputMode:       "append",
		InputState:      message.StreamStateCompleted,
		Index:           nextIndex,
		ContentType:     "text",
		StreamMessageID: previousID,
		SuggestPrompts: []message.SuggestPrompt{
			{Text: "继续说明"},
			{Text: "概括要点"},
		},
	})
	return err
}
```

| 状态 | SDK 常量 | 何时使用 |
| --- | --- | --- |
| `1` | `StreamStateGenerating` | 发送正文片段 |
| `10` | `StreamStateFinished` | 结束不带建议的回复 |
| `11` | `StreamStateGeneratingPrompts` | 正文已发完，仍在生成建议 |
| `20` | `StreamStateCompleted` | 完成回复，可在此片段附上建议 |

`StreamChunk.Validate()` 逐片检查参数。应用需要按顺序发送片段，并在收到结束片段的响应后停止发送。完整调用流程见[自动建议示例](../../../examples/suggestions/main.go)。

## 升级已有代码

`StreamChunk` 新增了切片字段 `SuggestPrompts`。按位置初始化的代码需要改用字段名。由于 Go 不支持直接比较含切片的结构体，请改为比较所需字段，并用 `slices.Equal` 比较建议列表。如果原先用 `StreamChunk` 作为映射的键，可改用流式消息 ID 和片段序号组成的结构体。

## 参数约束

根据更新方式和生成状态设置以下字段。

| 字段 | 说明 |
| --- | --- |
| `InputMode` | 省略或填 `append` 表示追加，`replace` 表示替换 |
| `InputState` | 根据上表选择正文或建议的生成状态 |
| `SuggestPrompts` | 仅状态 `20` 可填，省略时使用 nil。数量和长度限制与[单聊自动建议](c2c/send.md)相同 |
| `Index` | 从零开始，每发送一个新片段，调用方将序号加一 |
| `ContentType` | `text` 或 `markdown` |
| `StreamMessageID` | 第一段留空，之后填写上一次响应中的 ID |
| `Sequence` | Context 默认自动分配回复序号，也可显式管理 |
| `Wakeup` | 主动请求唤醒用户 |

## 错误恢复

后台业务可用 `Client.SendStreamChunk`。调用时显式提供 `ReplyTarget`，见[指定回复目标](../../getting-started/api-calls.md)。

## 注意事项

- 每次调用发送一个片段。请在应用中记录发送顺序并保存流的状态。
- 并发发送同一条流的片段可能破坏顺序。替换内容需保留已发送的前缀。
- `StreamResult.RemainingLength` 是 QQ 返回的剩余字符数，决定还能追加多少内容。
- 群聊、频道和频道私信不支持这种发送方式。
- 普通片段需提供回复来源。只有显式使用 `Wakeup` 才可无来源唤醒。平台仍检查资格和配额。
- 平台接收后仍可能遇到请求取消、连接中断或响应解析失败。SDK 不重试，也不自动从旧 ID 恢复。
- 如果发送方法同时返回了结果和错误（`err` 不为 nil），请先检查结果中保留的 `Raw`。直接重发可能让同一片段出现两次。

## 另请参阅

[发送单聊消息](c2c/send.md) · [引用与撤回](reference-and-recall.md) · [官方单聊流式接口](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_stream_messages.post.html)
