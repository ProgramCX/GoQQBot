# 接收单聊消息

注册 `OnMessage` 时指定单聊事件类型，就能接收没有命令前缀的单聊消息。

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

打开 QQ 机器人运营与管理后台的 **开发设置 → 事件订阅与回调**，将接入方式设为 **Webhook**。在 **接收事件配置** 中选择 **部分接收**，按事件标识勾选 「单聊事件」里的 **C2C消息事件**（`C2C_MESSAGE_CREATE`），然后保存设置。如果已选择 **全部接收**，可以跳过逐项勾选这一步。

[QQ 机器人运营与管理后台](https://q.qq.com/qqbot/dashboard/) · [配置 HTTPS 回调](../../../getting-started/events/webhook.md)

## 读取正文和图片

在机器人启动前调用下面的注册函数。示例把正文和图片附件交给业务函数。

```go
package guide

import (
	"context"

	"github.com/ProgramCX/GoQQBot/pkg/goqqrobot"
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func RegisterPrivateReceiver(bot *goqqrobot.Bot, consume func(context.Context, string, string, []message.MessageAttachment) error) {
	bot.OnMessage(message.C2C_MESSAGE_CREATE, func(ctx *types.Context) error {
		m, err := ctx.Message()
		if err != nil {
			return err
		}
		return consume(ctx.RequestContext(), m.SenderID(), m.Content, m.Images())
	})
}
```

## 选择字段

`ctx.Message()` 在本地解析消息，无需 API 客户端。返回的消息是独立副本，修改副本不会影响 SDK 保存的数据。

| 字段或方法 | 含义 |
| --- | --- |
| `ctx.Text()` | SDK 在路由时去掉首尾空白后的正文，命令仍保留 `/` |
| `m.Content` | QQ 发来的原始正文，保留所有空白字符 |
| `m.ID` | 收到的这条消息的 ID |
| `m.Author.UserOpenID` / `m.SenderID()` | 单聊中发送消息的用户标识 |
| `m.Author.Username`、`m.Author.Avatar` | QQ 随事件下发的昵称和头像 |
| `m.Attachments` | 当前消息本身的附件 |
| `m.Images()` | 当前消息中的图片附件，包括多层引用和转发消息中的图片 |
| `m.ARK` / `m.MsgElements` | 卡片数据，以及各层引用和转发条目 |

## 查询用户资料

已知用户的单聊 OpenID 时，调用 `GetUserInfo` 读取 QQ 当前返回的昵称、头像和主动消息接收开关。如果已关联应用且 QQ 返回了相关数据，结果还包含 `UnionOpenID`。

```go
package guide

import (
	"context"

	"github.com/ProgramCX/GoQQBot/pkg/api"
)

func ReadUserInfo(ctx context.Context, client *api.Client, userOpenID string) (*api.UserInfo, error) {
	return client.GetUserInfo(ctx, userOpenID)
}
```

## 注意事项

- 已匹配的命令优先处理，不会再进入普通消息函数。见[事件路由](../../../getting-started/events/routing.md)。
- 只有图片、没有文字的消息也会交给 `OnMessage`。用 `ctx.Text() == ""` 提前过滤会漏掉这类消息。
- 如需保存附件，请用附件中的 URL 下载文件。部分内置表情没有图片 URL。
- 用户资料查询要求机器人和用户为好友。QQ 在没有好友关系时返回 `40184001`。[官方用户资料接口](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_users_user_openid_info.get.html)
- `Raw` 或 `MessageScene` 可能含授权数据。把整份内容写入日志会暴露这些数据。

## 另请参阅

[发送单聊消息](send.md) · [读取富文本](../rich-content.md) · [官方单聊消息事件](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/c2c_message_create.html)
