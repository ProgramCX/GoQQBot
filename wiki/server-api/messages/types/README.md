# 选择消息类型

用 `pkg/message` 构造 `Outgoing` 消息。每次链式调用都会返回新值，原消息保持不变。构造与 `Build(scene)` 校验都在本地进行，调用 `Context.Reply` 或 `Client.SendReply` 时才发出请求。

## 按内容选择构造器

| 消息内容 | 构造方法 | 适用范围 |
| --- | --- | --- |
| [纯文本](text.md) | `message.Text` | 群聊、单聊、频道及频道私信 |
| [Markdown](markdown.md) | `message.Markdown`、`MarkdownTemplate` | 使用条件见下方注意事项 |
| [图文卡片](cards.md) | `message.Card` | QQ 单聊和群聊 |
| [ARK 模板](ark.md) | `message.Ark` | 旧协议 |
| [普通富媒体](../rich-media/README.md) | `message.Media(fileInfo)` | QQ 单聊和群聊 |
| 输入状态 | `message.Typing(seconds)` | 仅单聊 |

## 先在本地校验

下面的函数直接在本地校验消息，无需创建客户端或发送消息。

```go
package guide

import (
	"encoding/json"

	"github.com/ProgramCX/GoQQBot/pkg/message"
)

func BuildMessagePreview() (map[string]json.RawMessage, error) {
	return message.Markdown("## 订单完成\n请查看详情。").Build(message.SceneGroup)
}
```

## 扩展字段

用 `New(kind).WithField(name, value)` 添加新消息类型和字段。设置字段时，SDK 会将字段值编码成 JSON 并保存。后续修改原值不会影响消息。

用 `errors.Is(err, message.ErrInvalidMessage)` 判断本地消息错误。

## 注意事项

- 频道 Markdown 需要相应权限。旧 ARK 协议受模板和场景权限限制。
- 普通富媒体先在目标会话上传，再发送。输入状态的范围是 1 至 60 秒，由 SDK 校验。
- 本地校验通过后，QQ 还会检查权限和配额。消息审核、显示效果和文件有效期也取决于 QQ 的规则。
- 如果 SDK 发现字段组合违反已知规则，就会返回错误。`WithField` 无法覆盖 `msg_type`、`msg_id`、`event_id`、`msg_seq` 和 `is_wakeup`。
- 零值 `Outgoing` 无效。构造器会生成有效的消息结构。

## 另请参阅

[消息收发](../README.md) · [Markdown](markdown.md) · [官方消息类型](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/type/overview.html)
