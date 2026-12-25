# 处理错误与 panic

处理函数返回错误后，SDK 继续接收事件。通过 `WithErrorHandler` 更新告警、指标或业务归档，无需解析日志文本。

## 记录事件处理错误

下面的示例为 Bot 注册错误回调，只记录选定的诊断字段。

```go
package guide

import (
	"errors"
	"log/slog"

	"github.com/ProgramCX/GoQQBot/pkg/api"
	"github.com/ProgramCX/GoQQBot/pkg/goqqrobot"
	"github.com/ProgramCX/GoQQBot/shared/types"
)

func NewObservedBot(path string, logger *slog.Logger) (*goqqrobot.Bot, error) {
	return goqqrobot.NewBot(path, nil,
		goqqrobot.WithLogger(logger),
		goqqrobot.WithErrorHandler(func(_ *types.Context, err error) {
			var failure *types.HandlerError
			if errors.As(err, &failure) {
				logger.Error("处理失败", "event", failure.EventType, "stage", failure.Stage)
			}
			var remote *api.APIError
			if errors.As(err, &remote) {
				logger.Error("平台调用失败", "status", remote.StatusCode,
					"code", remote.Code, "trace", remote.TraceID)
			}
			var panicErr *types.PanicError
			if errors.As(err, &panicErr) {
				logger.Error("处理函数发生 panic")
			}
		}),
	)
}
```

错误回调在当前工作协程中同步执行，SDK 调用时不持有锁。示例同时开启了 SDK 日志与回调日志。实际应用可让回调只更新指标，避免同一次故障被记录两遍。

## 错误类型

根据错误类型或 `errors.Is` 的结果判断失败原因。

| 错误类型或判断方法 | 用途 |
| --- | --- |
| `*types.HandlerError` | 提供 `EventType`、`Stage` 和最初的错误，可通过 Unwrap 逐层查看错误链 |
| `*types.PanicError` | SDK 捕获并恢复了处理函数或观察函数中的 panic |
| `*api.APIError` | HTTP 状态、平台错误码及 TraceID |
| `errors.Is(err, message.ErrInvalidMessage)` | 在本地构造消息或检查消息是否适用于当前场景时出错 |
| `errors.Is(err, context.Canceled)` | 操作被取消，返回值可能还含其他错误 |

处理阶段包括 `decode`、`handler`、`task`、`logger` 和 `error_handler`。观察函数自身 panic 时，SDK 会隔离故障，不再递归调用该函数。

## 检查退出时返回的错误

实时观察故障后，仍需检查 `Run` 和 `Shutdown` 的返回值。退出流程见[运行与关闭](../getting-started/lifecycle.md)。

- Bot 分别保留事件处理和观察函数的第一个错误。即使没有配置日志器或观察函数，也会保留事件处理错误。
- `Run` 或 `Shutdown` 结束时，Bot 将保留的失败与关闭错误合并返回。

## 平台错误

处理 API 调用失败时，可用 `errors.As` 取出 API 错误，再按 `Code` 和 `StatusCode` 处理。`APIError.Error()` 不包含平台原始响应正文。人工排查时可显式读取 `DiagnosticMessage()`。

排查媒体请求失败的原因时，先区分以下情况。

- QQ 从 URL 下载失败。
- QQ 上传处理超时。
- 本地请求超时。
- 业务队列过载。

向 QQ 支持反馈时，可提供平台 TraceID。

## 处理凭证和主动消息错误

用 `errors.Is` 判断错误类别。需要区分具体原因时，可用 `errors.As` 取出 `*api.APIError` 并查看 `Code`。

| QQ 错误码 | SDK 错误 | 处理方法 |
| --- | --- | --- |
| `40011027` | `api.ErrTokenRejected` | 旧令牌已失效。查询请求可配置[自动重试](../getting-started/api-calls.md) |
| `40011028`、`40054004`、`40034101`、`40011036` | `api.ErrRelationshipInvalid` | 检查资源、好友关系、群成员身份或用户 ID。清理失效的映射，确认关系恢复后再发送 |
| `40034145`、`40034146` | `api.ErrProactiveQuotaExceeded` | 已达到单个用户或群每天 1000 条主动消息的上限。暂停主动发送，检查回复来源和序号是否正确 |
| `40054013` | `api.ErrProactiveDisabled` | 用户已拒收主动消息，待用户重新开启后再发送 |
| `40034105` | `api.ErrProactiveDisabled` | 群主或管理员可在机器人资料卡中开启群内主动发言。关闭期间可使用被动回复 |

## 注意事项

- 示例函数需传入非 nil 的日志器。
- SDK 可能同时调用多次观察函数。请让函数尽快返回，并将 Context 和错误对象视为只读数据。
- 整体格式化 Context、原始 Payload、`PanicError.Value` 或 `Stack` 可能暴露敏感信息。记录 TraceID 时也应排除任意 URL、凭证和完整载荷。
- 合并错误匹配 `context.Canceled` 时，仍可能含有 `HandlerError`。
- `DiagnosticMessage()` 会限制文本长度并尽量隐藏敏感信息。诊断文本可能变化，请用错误码判断如何处理。
- 发送消息或确认素材上传时，接口可能同时返回结果和错误。此时 HTTP 请求可能已经成功，错误出在解析响应的阶段。先核对结果中的 `Raw` 和业务状态，再判断操作是否成功。
- SDK 不自动重试消息 POST 或失败的业务处理。

## 另请参阅

[写入日志文件](write-log.md) · [API 调用指南](../getting-started/api-calls.md) · [官方错误码及 TraceID](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/api-call-guide.html)
