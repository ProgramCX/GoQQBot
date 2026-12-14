# 读取图片、表情、卡片与转发

通过 `ctx.Message()` 可以读取正文、附件、卡片和转发内容。无论事件来自 WebSocket 还是 Webhook，业务代码都使用同一套消息结构。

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

[各 Intent 对应的事件](../../getting-started/events/intents.md)

### 使用 Webhook

打开 QQ 机器人运营与管理后台的 **开发设置 → 事件订阅与回调**，将接入方式设为 **Webhook**。在 **接收事件配置** 中选择 **部分接收**，根据需要接收的消息类型勾选 `C2C_MESSAGE_CREATE` 和 `GROUP_AT_MESSAGE_CREATE`，然后保存设置。如果已选择 **全部接收**，可以跳过逐项勾选这一步。

[QQ 机器人运营与管理后台](https://q.qq.com/qqbot/dashboard/) · [配置 HTTPS 回调](../../getting-started/events/webhook.md)

## 将完整消息交给业务服务

下面的注册函数同时支持群聊中 @机器人的消息和单聊消息。回调只接收标准库的 `context.Context` 和消息数据，不依赖 SDK 的事件上下文或传输协议。

```go
package guide

import (
	"context"

	"github.com/ProgramCX/GoQQBot/pkg/goqqrobot"
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func RegisterRichReceiver(bot *goqqrobot.Bot, consume func(context.Context, *message.Received) error) {
	handler := func(ctx *types.Context) error {
		m, err := ctx.Message()
		if err != nil {
			return err
		}
		return consume(ctx.RequestContext(), m)
	}
	bot.OnMessage(message.C2C_MESSAGE_CREATE, handler)
	bot.OnMessage(message.GROUP_AT_MESSAGE_CREATE, handler)
}
```

业务服务可以把消息转换为自己的结构再保存。`ctx.Message()` 返回的切片和解析结果都是独立数据，修改后不会影响 SDK 保存的原始事件。

## 按消息内容选择读取方法

| 消息内容 | 读取方法 | 返回的数据 |
| --- | --- | --- |
| 原始文字、Unicode 表情或平台文本标签 | `m.Content` | 保留原始文字和标签 |
| 当前消息附件 | `m.Attachments` | URL、文件名、MIME、字节数和宽高等信息。需要文件内容时，请通过 URL 下载 |
| 当前消息和嵌套消息的附件 | `m.AllAttachments()` | 先列出当前消息的附件，再依次展开嵌套消息的附件。列表中没有标明每个附件来自哪条消息 |
| 当前消息和嵌套消息的图片 | `m.Images()` | 按 MIME 类型筛选图片附件，筛选时不看文件名或 URL |
| 语音结果 | 附件的 `VoiceWAVURL`、`ASRReferText` | QQ 返回的语音地址和识别文本，这两个字段可能为空 |
| 卡片、小程序、位置等 | `m.ARK` | QQ 提供的 JSON 字段 |
| 引用、并列或转发条目 | `m.MsgElements` | 保留各层的作者、消息索引、正文、附件和 ARK |
| 场景扩展 | `m.MessageScene.Lookup(key)` | 按 `key=value` 提取，保留值里的等号 |
| SDK 尚未定义对应结构的字段 | `m.Raw`、条目的 `Raw` | 原始 JSON |

`message.MessageAttachment` 和 `message.MessageScene` 是对应接收模型的兼容别名。SDK 仍保留旧的原始字段 `ArkData`、`Elements`。新代码可通过 `ARK` 和 `MsgElements` 直接读取结构化数据。

## 读取可选卡片字段

下面的函数在本地读取卡片中的 `jump_url`。卡片里可能没有跳转链接或图片 URL。

```go
package guide

import "github.com/ProgramCX/GoQQBot/pkg/message"

func CardJumpURL(m *message.Received) (string, bool, error) {
	if m == nil || m.ARK == nil {
		return "", false, nil
	}
	var target string
	present, err := m.ARK.Field("jump_url", &target)
	return target, present, err
}
```

读取卡片字段时，如果字段缺失，方法会返回 `false, nil`。如果 JSON 类型与目标类型不匹配，则返回解码错误。

对象或数组应解码到相应的业务结构。发送用的 [ARK 模板](types/ark.md)另有独立结构。

## 读取图片表情和引用消息

表情包以图片附件发送时，可以用 `Images()` 读取。内置表情、小程序和转发消息有时没有图片链接。

要查看附件来自哪条消息，或保留各层消息的作者和引用、转发关系，请遍历 `MsgElements`。如果合并转发中只有文字摘要，就无法逐条读取原消息。

QQ 用 `msg_idx/ref_msg_idx` 表示消息之间的引用关系。索引可能是临时值，引用关系也可能变化。要长期关联消息或撤回消息，请保存消息 ID。

## 注意事项

原始 JSON 可能包含授权信息，请在记录日志前隐藏敏感字段。

## 另请参阅

[接收单聊](c2c/receive.md) · [接收群聊](group/receive.md) · [引用与撤回](reference-and-recall.md) · [官方单聊接收模型](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/c2c_message_create.html) · [官方群聊接收模型](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_at_message_create.html)
