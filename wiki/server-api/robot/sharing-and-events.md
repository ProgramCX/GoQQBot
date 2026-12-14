# 分享机器人链接并接收事件

要区分不同渠道发出的邀请，可以通过 `robot.Client.GenerateShareLink` 附带渠道标记。用户使用链接添加机器人后，QQ 会将该标记传回应用。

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

打开 QQ 机器人运营与管理后台的 **开发设置 → 事件订阅与回调**，将接入方式设为 **Webhook**。在 **接收事件配置** 中选择 **部分接收**，按事件标识勾选 `FRIEND_ADD`、`FRIEND_DEL`、`GROUP_ADD_ROBOT`、`GROUP_DEL_ROBOT` 等所需事件，然后保存设置。如果已选择 **全部接收**，可以跳过逐项勾选这一步。

[QQ 机器人运营与管理后台](https://q.qq.com/qqbot/dashboard/) · [配置 HTTPS 回调](../../getting-started/events/webhook.md)

## 生成分享链接

```go
package guide

import (
	"context"
	"fmt"

	"github.com/ProgramCX/GoQQBot/pkg/api"
	"github.com/ProgramCX/GoQQBot/pkg/api/robot"
)

func GenerateInvite(ctx context.Context, client *api.Client, source string) (string, error) {
	link, err := robot.NewClient(client).GenerateShareLink(ctx, source)
	if err != nil {
		return "", fmt.Errorf("生成分享链接: %w", err)
	}
	return link.URL, nil
}
```

`source` 是应用设置的渠道标记，对应协议的 `callback_data`。无需区分邀请来源时可留空，填写时最长 32 个字符。

## 接收生命周期事件

通过 [`OnEvent` 路由](../../getting-started/events/routing.md)注册所需事件。

- `FRIEND_ADD` 和 `FRIEND_DEL`。
- `GROUP_ADD_ROBOT` 和 `GROUP_DEL_ROBOT`。

请按 QQ 官方文档中对应事件的数据结构解析 `ctx.Payload.D`。

```go
package guide

import (
	"context"
	"encoding/json"

	"github.com/ProgramCX/GoQQBot/pkg/goqqrobot"
	"github.com/ProgramCX/GoQQBot/pkg/message"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func RegisterFriendEvents(bot *goqqrobot.Bot, consume func(context.Context, json.RawMessage) error) {
	bot.OnEvent(message.FRIEND_ADD, func(ctx *types.Context) error {
		// 复制后交给业务；不要记录整份授权载荷。
		data := append(json.RawMessage(nil), ctx.Payload.D...)
		return consume(ctx.RequestContext(), data)
	})
}
```

## 注意事项

- 收到分享链接的人可能看到参数中的密钥或个人敏感信息。QQ 回传这些参数后，请按应用的业务规则校验参数值。
- SDK 提供事件名和原始事件数据。对于没有对应结构体的字段，可直接读取原始数据。注册 `OnEvent` 后，还要按接入方式订阅相应事件。
- `Context.Reply` 能自动为消息事件和会话类型明确的交互事件选择回复对象。生命周期事件不一定支持该入口。
- 如果 QQ 允许使用外层事件 ID 回复，请调用 [`Client.SendReply`](../../getting-started/api-calls.md)，指定会话类型和接收者，并将外层事件的 ID 填入 `EventID`。

## 另请参阅

[官方分享接口](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_generate_url_link.post.html) · [事件订阅与路由](../../getting-started/events/routing.md) · [显式 API 调用](../../getting-started/api-calls.md)
