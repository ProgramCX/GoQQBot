# 调用 OpenAPI

在事件处理函数里，可以直接调用 `ctx.Reply` 或 `ctx.UploadFile`。定时任务和后台服务可以用 `*api.Client` 直接调用 OpenAPI，无需启动 Bot 或模拟收到的事件。

## 指定回复对象

将下面的函数放入业务包，调用时传入客户端。其余两个参数从[单聊事件](../server-api/messages/c2c/receive.md)中取出，分别是 `userOpenID` 和 `sourceMessageID`。

```go
package guide

import (
	"context"
	"time"

	"github.com/ProgramCX/GoQQBot/pkg/api"
	"github.com/ProgramCX/GoQQBot/pkg/message"
)

func ReplyToUser(parent context.Context, client *api.Client, userOpenID, sourceMessageID string) (*message.ReplyResult, error) {
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	return client.SendReply(ctx, message.ReplyTarget{
		Scene:     message.SceneC2C,
		ID:        userOpenID,
		MessageID: sourceMessageID,
	}, message.Text("业务已处理"))
}
```

`ReplyTarget.MessageID` 与 `EventID` 二选一。回复消息时填消息的 `d.id`。回复允许机器人回应的事件时填事件外层的 `id`。[引用与撤回](../server-api/messages/reference-and-recall.md)说明了这些标识的区别。

主动消息（proactive message）使用 `Client.SendMessage(ctx, message.Target{...}, outgoing)`。在单聊里唤醒用户时，调用 `SendWakeup`。

## 注入 HTTP 客户端

应用已经有 HTTP 客户端时，可以通过 `api.WithHTTPClient` 交给 SDK 使用。

```go
package guide

import (
	"net/http"
	"time"

	"github.com/ProgramCX/GoQQBot/pkg/api"
)

func NewClient(appID, appSecret string) *api.Client {
	httpClient := &http.Client{Timeout: 15 * time.Second}
	return api.NewClient(appID, appSecret, api.WithHTTPClient(httpClient))
}
```

SDK 默认客户端的超时时间为 30 秒。如果传入自己的客户端，获取令牌和调用 API 都会用它。客户端和底层连接由你管理。

## 调用 SDK 尚未封装的接口

SDK 还没有封装某个接口时，可以用 `Request` 发送 JSON 请求。请查阅该接口的官方文档，按要求设置路径和请求体，确认所需权限和返回值。

```go
package guide

import (
	"context"

	"github.com/ProgramCX/GoQQBot/pkg/api"
)

func RequestJSON(ctx context.Context, client *api.Client, method, path string, body any) ([]byte, error) {
	return client.Request(ctx, method, path, body)
}
```

`path` 填写 OpenAPI 的相对路径，如 `/users/@me`。查询参数用 `url.Values.Encode()` 编码。`Get`、`Post`、`Put`、`Delete` 共用同一套请求逻辑。



## 注意事项

- 请从实际收到的事件中获取用户标识和消息 ID。普通 QQ 号和引用索引不能替代这两个值。
- 用 `Client.SendReply` 回复同一条消息多次时，用 `.Sequence(n)` 为每次回复编号。通过事件上下文的新版回复方法发送时，SDK 会统一编号。
- 主动发送时，QQ 会检查发送资格、额度和接收方状态。即使省略回复来源，QQ 也会做这些检查。
- 客户端开始处理请求后，并发修改配置可能产生数据竞争。
- 使用 `Request` 时，请按接口文档填写请求字段。路径只能填 OpenAPI 相对路径，不能传完整 URL。请求体请传入 Go 值。如果传入已编码的 JSON 字符串，SDK 会再编码一次。
- SDK 不会自动重试发送和上传。即使请求超时，QQ 也可能已经处理成功。如果调用同时返回结果和错误，先检查结果中的 `Raw`。直接重发可能会重复发送或上传。

## 另请参阅

[获取访问凭证](credentials.md) · [错误处理与 TraceID](../logging/errors.md) · [官方 API 调用指南](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/api-call-guide.html) · [调用未封装的官方接口](../advanced/raw-api.md)
