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



## 为查询请求设置重试次数

默认情况下，SDK 只发送一次请求。创建客户端时，可用 `api.WithGETRetries` 为没有请求体的 GET 查询设置额外的尝试次数。

```go
package guide

import "github.com/ProgramCX/GoQQBot/pkg/api"

func NewQueryClient(appID, appSecret string) *api.Client {
	return api.NewClient(appID, appSecret, api.WithGETRetries(2))
}
```

这里的 `2` 表示首次请求失败后最多再试两次，合计最多三次。SDK 将重试次数限制在 0 至 5 次，超出范围的值按最近的边界处理。所有尝试共用调用方传入的上下文，取消上下文会中止等待。

SDK 根据 QQ 返回的错误码判断是否重试。`APIError.Retryable()` 可用于查询该错误码是否允许重试。

| QQ 错误码 | 开启 GET 重试后的处理方式 |
| --- | --- |
| `40011027` | SDK 将被拒绝的令牌标为失效，重新获取令牌后再试一次。并发请求共用刷新结果 |
| `50000000` 至 `59999999` | SDK 按尝试次数将等待时间从 1 秒逐次加倍，并加入小于本次基础等待时间一半的随机延迟 |
| 其他错误码 | 直接返回错误，按[错误处理指南](../logging/errors.md)检查参数、权限或业务状态 |

即使关闭重试，SDK 收到 `40011027` 后也会将对应的旧令牌标为失效，下一次请求会重新获取令牌。令牌刷新失败、网络错误和单独的 HTTP 状态码都不会触发上述重试。

SDK 不自动重发写入请求。如果需要重试被动消息，请沿用原来的 `msg_id` 和 `msg_seq`，避免 QQ 将重试识别为新消息。持续异常调用可能导致 QQ 暂停机器人使用相应接口。详见[QQ 官方错误处理与重试策略](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/api-call-guide.html)。

## 注意事项

- 请从实际收到的事件中获取用户标识和消息 ID。普通 QQ 号和引用索引不能替代这两个值。
- 用 `Client.SendReply` 回复同一条消息多次时，用 `.Sequence(n)` 为每次回复编号。通过事件上下文的新版回复方法发送时，SDK 会统一编号。
- 主动发送时，QQ 会检查发送资格、额度和接收方状态。即使省略回复来源，QQ 也会做这些检查。
- 客户端开始处理请求后，并发修改配置可能产生数据竞争。
- 使用 `Request` 时，请按接口文档填写请求字段。路径只能填 OpenAPI 相对路径，不能传完整 URL。请求体请传入 Go 值。如果传入已编码的 JSON 字符串，SDK 会再编码一次。
- SDK 不会自动重试发送和上传。即使请求超时，QQ 也可能已经处理成功。如果调用同时返回结果和错误，先检查结果中的 `Raw`。直接重发可能会重复发送或上传。

## 另请参阅

[获取访问凭证](credentials.md) · [错误处理与 TraceID](../logging/errors.md) · [官方 API 调用指南](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/api-call-guide.html) · [调用未封装的官方接口](../advanced/raw-api.md)
